/*
   REFERENCES
   Packages
   - https://pkg.go.dev/strings
   - https://pkg.go.dev/regexp
   - https://pkg.go.dev/time#Time.Format
   - https://pkg.go.dev/slices#DeleteFunc
   - https://pkg.go.dev/golang.org/x/text/cases#Caser.String

   Misc
   - https://go.dev/tour/moretypes/1
   - https://go.dev/doc/tutorial/database-access
   - https://regex101.com
   - https://www.alexedwards.net/blog/an-introduction-to-packages-imports-and-modules
   - https://stackoverflow.com/questions/76895145/go-access-struct-property-by-index

   Health
   - https://www.who.int/docs/default-source/wpro---documents/posters/food-safety/dietary-restrictions-infographic---digital---english-wpro.pdf?sfvrsn=5b52bc9f_3
   - https://www.healthline.com/nutrition/most-common-dietary-restrictions
*/

package searchlogic

import (
	"backend/models"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

// var *db/
const parameters = 2

// Get the minimum distance for scoring
func DistStats(slice *[]models.SearchResult) (float64, float64, int) {
	total_min := math.Inf(1)
	total_max := math.Inf(-1)
	var max_pos int
	for index, r := range *slice {
		if *r.DistanceMiles < 0 {
			continue
		}
		if *r.DistanceMiles < total_min {
			total_min = *r.DistanceMiles
		}
		if *r.DistanceMiles > total_max {
			max_pos = index
			total_max = *r.DistanceMiles
		}
	}
	return total_min, total_max, max_pos
}

// Returns a nonnegative dollar amount
func ParseDollarValue(input string) (float64, error) {

	input = strings.ToLower(input)
	if input == "null" || input == "n/a" || input == "" {
		return -1, nil
	}
	if input == "free" {
		return 0, nil
	}

	input = strings.ReplaceAll(input, "$", "")
	var contains_period bool = false

	// Change input to only numeric and . values (assumes nonneg values)
	input = strings.Join(strings.FieldsFunc(input, func(c rune) bool {
		if unicode.IsDigit(c) {
			return false
		}
		if c == '.' && contains_period == false {
			contains_period = true
			return false
		}
		return true
	}), "")

	if input == "" {
		return -1, nil
	}

	return strconv.ParseFloat(input, 64)
}

// Compiles a list of allergens based off regex matches.
// If food entry contains any allergens in this list, it will be removed
func GetAllergensFromSearch(input_text *string) ([]string, []string) {
	alist := []string{}
	dlist := []string{}

	// Dietary Restriction detection
	MatchAppend(&dlist, input_text, `veg[ea]n`, `Vegan`)
	MatchAppend(&dlist, input_text, `veg[ae]t[aei]r[ei][ae]n`, `Vegetarian`)
	MatchAppend(&dlist, input_text, `pes[ck][ae]t[aei]r[ei][ae]n`, `Pescatarian`)

	MatchAppend(&alist, input_text, `lacto(es|se)[-\s]+intol(|l)er[ae]nt`, `Dairy`)
	MatchAppend(&alist, input_text, `glut[ei]n[-\s]+fre+`, `Gluten`)

	// Allergen detection
	AppendAllergens(&alist, input_text, `((tree\s+nut(?:s|))|\S+)\s+allergy`, 1)
	AppendAllergens(&alist, input_text, `allerg(?:ic|y)\s+to\s+((tree\s+nut(?:s|))|\S+)`, 1)
	AppendAllergens(&alist, input_text, `((tree\s+nut(?:s|))|\S+)(?:-|\s+)intolerant`, 1)
	AppendAllergens(&alist, input_text, `intoleran(?:ce|t)\s+to\s+((tree\s+nut(?:s|))|\S+)`, 1)
	AppendAllergens(&alist, input_text, `hypersensitiv(?:e|ity)\s+to\s+((tree\s+nut(?:s|))|\S+)`, 1)
	AppendAllergens(&alist, input_text, `react(?:ion|s)\s+(?:to|from)\s+((tree\s+nut(?:s|))|\S+)`, 1)
	AppendAllergens(&alist, input_text, `((tree\s+nut(?:s|))|\S+)[-\s]+free`, 1)

	fmt.Printf("Allergens: %v\n", alist)
	fmt.Printf("Dietary Restrictions: %v\n", dlist)

	return alist, dlist
}

// Appends captured allergens into the current list in the parameter. Capturing int selects which subgroup to append to list
func AppendAllergens(current *[]string, input_text *string, pattern string, capturing int) {
	// Compile pattern
	var re, err = regexp.Compile(pattern)
	if err != nil {
		fmt.Println("Error: Pattern '" + pattern + "' failed to compile")
		return
	}

	// Append results to string
	matches := re.FindAllStringSubmatch(*input_text, -1)

	for _, allergen := range matches {
		// If condition avoids duplicate cases
		if !slices.Contains(*current, allergen[capturing]) {
			*input_text = strings.ReplaceAll(*input_text, allergen[0], "")
			*input_text = strings.ReplaceAll(*input_text, allergen[capturing], "")
			*current = append(*current, cases.Title(language.Und, cases.NoLower).String(allergen[capturing]))
		}
	}
}

// Gets the score of one foodentry; dependent on scoring coefficients
func SetScores(results *[]models.SearchResult, weights *[parameters]int8) error {
	// Scores based on the weighting. Should be easy to decide since weights are same across every entry
	// Weight (desired) reference
	// Weight >  0 ==> Score ascending
	// Weight == 0 ==> Do not score
	// Weight <  0 ==> Score descending
	var err error

	if len(*results) <= 1 {
		return nil
	}

	// Distance calculation
	if weights[0] != 0 {
		var dmin, dmax, offset_dist, control, calc float64
		var dpos int
		// Obtain least distance reference for 100
		dmin, dmax, dpos = DistStats(results)
		dmax -= dmin

		if dmax != 0 {
			// See derivations.pdf for further reference
			control = 99 / (math.Pi * dmax * dmax)

			// Add result from distance score model to score
			for index, e := range *results {
				if *e.DistanceMiles < 0 {
					(*results)[index].MatchScore = -1
				} else {
					offset_dist = (*e.DistanceMiles - dmin)
					calc = 100 / (1 + control*offset_dist*offset_dist*math.Pi)
					fmt.Printf("Distance: %g, Score: %g\n", *e.DistanceMiles, calc)
					(*results)[index].MatchScore = calc
				}
			}
		} else {
			// Only one reference point found; no need to find model
			(*results)[dpos].MatchScore += 100
			for index, e := range *results {
				if *e.DistanceMiles < 0 {
					(*results)[index].MatchScore = -1
				}
			}
		}
	}

	// Price calculation
	if (*weights)[1] != 0 {
		// Exclusive vars to calculate scores for prices
		var price float64
		model_prices := []float64{}
		result_prices := []float64{}
		result_pos := []int{}
		price_coefs := [2]float64{0, 0}

		// Prepare price coefficients for scoring prices
		for index, e := range *results {
			//println(e.Price)
			price, err = ParseDollarValue(e.Price)
			if err != nil {
				fmt.Printf("search: Failed to parse price for MenuItemID %v\n", e.MenuItemID)
				model_prices = append(model_prices, -1)
			} else {
				model_prices = append(model_prices, price)
				if price >= 0 && (*results)[index].MatchScore >= 0 {
					result_pos = append(result_pos, index)
					result_prices = append(result_prices, price)
				} else {
					(*results)[index].MatchScore = -1
				}
			}
		}
		fmt.Printf("Model Prices: %v\n", model_prices)
		fmt.Printf("Result Prices: %v\n", result_prices)

		// Sort by price ascending or price descending depending on weight > 0, weight < 0
		if len(result_prices) > 2 {
			result_pos = nil
			if (*weights)[1] > 0 {
				price_coefs, err = GetCoefs(model_prices, true)
			} else {
				price_coefs, err = GetCoefs(model_prices, false)
			}
			if err != nil {
				return fmt.Errorf("Error encountered in obtaining price coefficients: %v", err)
			}

			//fmt.Printf("Price coefficients: %v\n", price_coefs)
			model_prices = nil // We're done with this

			// Now add scores for each price
			var calc float64
			for index, e := range result_prices {
				if e == -1 || (*results)[index].MatchScore == -1 {
					// Error happened, set score to 0
					(*results)[index].MatchScore = -1
				} else {
					calc = 100 / (1 + math.Exp(-price_coefs[0]*e-price_coefs[1]))
					fmt.Printf("Price: %g, Score: %g\n", e, calc)
					(*results)[index].MatchScore += calc
				}
			}
		} else if len(result_prices) == 2 {
			// Only two non-null prices found
			if result_prices[0] > result_prices[1] {
				(*results)[result_pos[1]].MatchScore += 100.0
			} else {
				(*results)[result_pos[0]].MatchScore += 100.0
			}
			fmt.Println("Warning: no prices found")
		} else if len(result_prices) == 1 {
			// Only one non-null price found
			(*results)[result_pos[0]].MatchScore += 100.0
		}
	}

	/*fmt.Println("Final scores for search results")
	for index, e := range *results {
		fmt.Printf("Index: %d, Distance: %g, Price: %s, Score: %g\n", index, *e.DistanceMiles, e.Price, e.MatchScore)
	} */
	return nil
}

// Creates scoring weights based off of search parsing (using regex for now).
// ex. "cheap" adds weight to price (ascending), "near me" adds weight to distance (ascending)
func GetWeights(input_text *string) ([parameters]int8, error) {
	scores := [parameters]int8{0, 0}

	// WIP - testing to find matches, use if regexp.MatchString(``, input_text) -> score[parameter] +/- 1 depending on ascending/descending order
	// Distance ascending
	MatchIndicate(&scores, input_text, 0,
		`((near|around|(close|next)\s+to)\s+(here|me))|(near|close)by|((clos|near)est)|in\s+(proximity|(a\s+|)short\s+(distance))`+
			`|(low|small|close|short(est|))[-\s]+distance`)

	// Price ascending
	MatchIndicate(&scores, input_text, 1, `(low(est|)|best)[-\s]+(value|cost|price)|cheap(est|)|affordable|budget`)

	// If nothing found, set default to distance
	// Only have one other parameter to check
	if scores[1] == 0 {
		fmt.Println("Price not indicated, resorting to distance default")
		scores[0] = 1
	}
	return scores, nil
}

// Appends a desired "insert" string to a list if the input text matches the pattern
func MatchAppend(ls *[]string, input_text *string, pattern, insert string) {
	var err error
	var re *regexp.Regexp
	re, err = regexp.Compile(pattern)

	if err != nil {
		fmt.Printf("Error: Failed to compile %s\n", pattern)
		return
	}

	to_remove := re.FindAllString(*input_text, -1)
	if len(to_remove) > 0 {
		*ls = append(*ls, insert)
		for _, val := range to_remove {
			*input_text = strings.ReplaceAll(*input_text, val, "")
		}
	}
}

// Is nearly identical to match_append except instead of appending to a list, the match lights an indicator
func MatchIndicate(indicators *[parameters]int8, input_text *string, index int, pattern string) {
	var re *regexp.Regexp
	var err error

	re, err = regexp.Compile(pattern)
	if err != nil {
		fmt.Printf(`Error: Failed to compile %s\n`, pattern)
		return
	}

	to_remove := re.FindAllString(*input_text, -1)
	if len(to_remove) > 0 {
		//fmt.Printf("found: %v\n", to_remove)
		indicators[index] = 1
		for _, val := range to_remove {
			//fmt.Println(val)
			*input_text = strings.ReplaceAll(*input_text, val, "")
		}
	}
}
