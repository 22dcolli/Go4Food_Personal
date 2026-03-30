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

package main

import (
	"fmt"
	"math"
	"models/models"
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

var allergens []string
var restrictions []string

// Main function not necessary; only for testing
func main() {
	set_scores(&my_entries, &[2]int8{1, 1})
	sort_entry_by(&my_entries, "score", true)

	fmt.Printf("Results:\n")
	for i, r := range my_entries {
		fmt.Printf("[Rank %d] Name: %s, Distance: %g, Price: %s, Score: %g\n", i, r.Name, *r.DistanceMiles, r.Price, r.MatchScore)
	}
}

// Obtains a sorted list of entries based on what the user searches for
func search(input_text string, results *[]models.SearchResult) error {
	// Validates and formats the string for security and easier parsing
	input_text = strings.ToValidUTF8(input_text, "")

	input_text = strings.Join(strings.FieldsFunc(input_text, func(r rune) bool {
		return !(unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsSpace(r) || r == '-')
	}), "")

	input_text = strings.ToLower(input_text)

	fmt.Println(input_text)

	// Get allergens (by profile data or search query)
	allergens, restrictions = get_allergens_from_search(&input_text)

	//fmt.Printf("string: %v\n", input_text)

	// Get scoring weights by parsing search terms
	score_weights, err := get_weights(&input_text)
	if err != nil {
		return err
	}

	fmt.Printf("Score weights: %v\n", score_weights)

	// !! We get the results here!! //

	// Clean input text
	input_text = strings.Join(strings.FieldsFunc(input_text, func(r rune) bool {
		return !(unicode.IsLetter(r) || unicode.IsSpace(r))
	}), "")

	string_splits := strings.Split(input_text, " ")
	string_splits = slices.DeleteFunc(string_splits, func(s string) bool { return s == "" })
	fmt.Printf("Splits: %v\n", string_splits)
	input_text = strings.Join(string_splits, " ")

	fmt.Printf("Final string: %s\n", input_text)

	// Perform database query

	// Check if we found anything
	if len(*results) <= 0 {
		fmt.Println("Nothing found")
		return nil
	}

	// Since default is distance = 1 if nothing was indicated, both weights are one when score_weights[0] == score_weights[1]
	if score_weights[0] == score_weights[1] {
		// Sort by
		err = set_scores(results, &score_weights)
		if err != nil {
			fmt.Printf("Error in setting scores: %v\n", err)
			return err
		}
	}

	if score_weights[0] == score_weights[1] {
		sort_entry_by(results, "score", true)
	} else if score_weights[1] == 1 {
		sort_entry_by(results, "price", false)
	} else {
		sort_entry_by(results, "distance", false)
	}

	// Display results in terminal (for debugging)
	fmt.Printf("All done\n\n")
	fmt.Printf("Searched String: %v\n", input_text)
	fmt.Printf("Allergens: %v\n", allergens)
	fmt.Printf("Dietary Restrictions: %v\n", restrictions)
	fmt.Printf("Results:\n")
	for i, r := range *results {
		fmt.Printf("[Rank %d] Name: %s, Distance: %g, Price: %s, Score: %g\n", i, r.Name, *r.DistanceMiles, r.Price, r.MatchScore)
	}

	// Results are modified in-place; no need to return a new list
	return nil
}

// Get the minimum distance for scoring
func dist_stats(slice *[]models.SearchResult) (float64, float64, int) {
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
func parseDollarValue(input string) (float64, error) {

	input = strings.ToLower(input)
	if input == "null" || input == "n/a" {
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

	return strconv.ParseFloat(input, 64)
}

// Compiles a list of allergens based off regex matches.
// If food entry contains any allergens in this list, it will be removed
func get_allergens_from_search(input_text *string) ([]string, []string) {
	alist := []string{}
	dlist := []string{}

	// Dietary Restriction detection
	match_append(&dlist, input_text, `veg[ea]n`, `Vegan`)
	match_append(&dlist, input_text, `veg[ae]t[aei]r[ei][ae]n`, `Vegetarian`)
	match_append(&dlist, input_text, `pes[ck][ae]t[aei]r[ei][ae]n`, `Pescatarian`)
	match_append(&dlist, input_text, `lacto(es|se)[-\s]+intol(|l)er[ae]nt`, `LactoseIntolerant`)
	match_append(&dlist, input_text, `glut[ei]n[-\s]+fre+`, `GlutenFree`)

	// Allergen detection
	append_allergens(&alist, input_text, `((tree\s+nut(?:s|))|\S+)\s+allergy`, 1)
	append_allergens(&alist, input_text, `allerg(?:ic|y)\s+to\s+((tree\s+nut(?:s|))|\S+)`, 1)
	append_allergens(&alist, input_text, `((tree\s+nut(?:s|))|\S+)(?:-|\s+)intolerant`, 1)
	append_allergens(&alist, input_text, `intoleran(?:ce|t)\s+to\s+((tree\s+nut(?:s|))|\S+)`, 1)
	append_allergens(&alist, input_text, `hypersensitiv(?:e|ity)\s+to\s+((tree\s+nut(?:s|))|\S+)`, 1)
	append_allergens(&alist, input_text, `react(?:ion|s)\s+(?:to|from)\s+((tree\s+nut(?:s|))|\S+)`, 1)
	append_allergens(&alist, input_text, `((tree\s+nut(?:s|))|\S+)[-\s]+free`, 1)

	//fmt.Printf("Allergens: %v\n", alist)
	//fmt.Printf("Dietary Restrictions: %v\n", dlist)

	return alist, dlist
}

// Appends captured allergens into the current list in the parameter. Capturing int selects which subgroup to append to list
func append_allergens(current *[]string, input_text *string, pattern string, capturing int) {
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
func set_scores(results *[]models.SearchResult, weights *[parameters]int8) error {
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
		dmin, dmax, dpos = dist_stats(results)
		dmax -= dmin

		if dmax != 0 {
			// See derivations.pdf for further reference
			control = 99 / (math.Pi * dmax * dmax)
			var bad_dist_ctr int = 0

			// Add result from distance score model to score
			for index, e := range *results {
				if *e.DistanceMiles < 0 {
					bad_dist_ctr++
					(*results)[index].MatchScore = 0
				} else {
					offset_dist = (*e.DistanceMiles - dmin)
					calc = 100 / (1 + control*offset_dist*offset_dist*math.Pi)
					fmt.Printf("Distance: %g, Score: %g\n", *e.DistanceMiles, calc)
					(*results)[index].MatchScore = calc
				}
			}

			if bad_dist_ctr == len(*results) {
				fmt.Printf("No valid distances found; cannot sort by distance")
				weights[0] = 0
			}
		} else {
			// Only one reference point found; no need to find model
			(*results)[dpos].MatchScore += 100
			for index, e := range *results {
				if *e.DistanceMiles < 0 {
					(*results)[index].MatchScore = 0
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
			price, err = parseDollarValue(e.Price)
			if err != nil {
				fmt.Printf("search: Failed to parse price for MenuItemID %v\n", e.MenuItemID)
				model_prices = append(model_prices, -1)
			} else {
				model_prices = append(model_prices, price)
				if price >= 0 {
					result_pos = append(result_pos, index)
					result_prices = append(result_prices, price)
				}
			}
		}
		fmt.Printf("Model Prices: %v\n", model_prices)
		fmt.Printf("Result Prices: %v\n", result_prices)

		// Sort by price ascending or price descending depending on weight > 0, weight < 0
		if len(result_prices) > 2 {
			result_pos = nil
			price_coefs, err = get_coefs(model_prices)
			if err != nil {
				return fmt.Errorf("Error encountered in obtaining price coefficients: %v", err)
			}

			if price_coefs[0] == 0 && price_coefs[1] == 0 {
				weights[1] = 0
				fmt.Println("Warning: all prices equal")
				return nil
			}

			//fmt.Printf("Price coefficients: %v\n", price_coefs)
			model_prices = nil // We're done with this

			// Now add scores for each price
			var calc float64
			for index, e := range result_prices {
				calc = 100 / (1 + math.Exp(-price_coefs[0]*e-price_coefs[1]))
				fmt.Printf("Price: %g, Score: %g\n", e, calc)
				(*results)[index].MatchScore += calc
			}

		} else if len(result_prices) == 2 {
			// Only two non-null prices found
			if result_prices[0] > result_prices[1] {
				(*results)[result_pos[1]].MatchScore += 100.0
			} else {
				(*results)[result_pos[0]].MatchScore += 100.0
			}
		} else if len(result_prices) == 1 {
			// Only one non-null price found
			(*results)[result_pos[0]].MatchScore += 100.0
		} else {
			weights[1] = 0
			fmt.Println("Warning: no prices found")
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
func get_weights(input_text *string) ([parameters]int8, error) {
	scores := [parameters]int8{0, 0}

	// WIP - testing to find matches, use if regexp.MatchString(``, input_text) -> score[parameter] +/- 1 depending on ascending/descending order
	// Distance ascending
	match_indicate(&scores, input_text, 0,
		`((near|around|(close|next)\s+to)\s+(here|me))|(near|close)by|((clos|near)est)|in\s+(proximity|(a\s+|)short\s+(distance))`+
			`|(low|small|close|short(est|))[-\s]+distance`)

	// Price ascending
	match_indicate(&scores, input_text, 1, `(low(est|)|best)[-\s]+(value|cost|price)|cheap(est|)|affordable|budget`)

	// If nothing found, set default to distance
	// Only have one other parameter to check
	if scores[1] == 0 {
		fmt.Println("Price not indicated, resorting to distance default")
		scores[0] = 1
	}
	return scores, nil
}

// Appends a desired "insert" string to a list if the input text matches the pattern
func match_append(ls *[]string, input_text *string, pattern, insert string) {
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
func match_indicate(indicators *[parameters]int8, input_text *string, index int, pattern string) {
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
