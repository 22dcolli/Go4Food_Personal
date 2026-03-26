/*
   REFERENCES
   Packages
   - https://pkg.go.dev/strings
   - https://pkg.go.dev/regexp
   - https://pkg.go.dev/time#Time.Format
   - https://pkg.go.dev/slices#DeleteFunc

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
)

// var *db/
const parameters = 2

var filters = models.FilterResponse{
	Message:  "Working",
	Distance: 5.0,
	Price:    12.34,
}

var allergens []string

func main() {
	get_allergens_from_search("allergic to peanuts")

	var c, err = get_coefs([]int{1, 2}, false)
	fmt.Println(c)
	fmt.Printf("Any error?: %v\n", err)
	c, err = get_coefs([]int{1, 2, 3}, true)
	fmt.Println(c)
	fmt.Printf("Any error?: %v\n", err)

	sort_entry_by(&my_entries, "price")
	sort_entry_by(&my_entries, "distance")
}

// Obtains a sorted list of entries based on what the user searches for
func search(input_text string) error {
	// Validates and formats the string for security and easier parsing
	input_text = strings.ToValidUTF8(input_text, "")
	input_text = strings.ToLower(input_text)

	prices := []float64{}
	price_coefs := [2]float64{0, 0}
	var price float64
	var err error

	// - Get database data (Requires database implementation)
	// - One database Query for in-memory list (RAM access vs. database query)
	entries := []models.SearchResult{}

	// - Get allergens (by profile data or search query)
	allergens = get_allergens_from_search(input_text)

	// - Get scoring weights by parsing search terms
	score_weights, err := get_weights(input_text)
	if err != nil {
		return err
	}

	// Prepare price coefficients for scoring prices
	if score_weights[1] != 0 {
		for i := range entries {
			price, err = strconv.ParseFloat(entries[i].Price, 64)
			if err != nil {
				fmt.Printf("search: Failed to parse price for MenuItemID %v", entries[i].MenuItemID)
			} else {
				prices = append(prices, price)
			}
		}

		// Sort by price ascending or price descending depending on weight > 0, weight < 0
		if score_weights[1] > 0 {
			price_coefs, err = get_coefs(prices, true)
		} else {
			price_coefs, err = get_coefs(prices, false)
		}
		if err != nil {
			fmt.Printf("Error encountered in obtaining price coefficients: %v", err)
		}
	}

	// - Score the rest of entries
	for i := range entries {
		entries[i].MatchScore, err = get_score(entries[i], &score_weights, &price_coefs)
		if err != nil {
			fmt.Printf("Failed to set ResultScore at MenuItemID = %v", entries[i].MenuItemID)
		}
	}

	// - Sort entries by score by parallel mergesorting or ORDER BY clause (may require benchmarking)
	//			Note: score differs between searches, so cache unsorted list because inserting values
	// 				  because inserting scores into db would require another db access
	// 				  (1 access to cache list then sort, 2 to insert score and then query by sorting)
	sort_entry_by(&entries, "score")

	// - Display sorted entries in front end (requires frontend call) (may be separated into different method)
	// RESULTING ENTRIES SHOULD NOT BE DELETED! They can be used for sorting by price, distance, etc
	//
	// But what happens when filters are reapplied?
	return nil
}

// Creates scoring weights based off of search parsing (using regex for now).
// ex. "cheap" adds weight to price (ascending), "near me" adds weight to distance (ascending)
func get_weights(input_text string) ([parameters]uint8, error) {
	// Ideal weights:
	// proximity, ratings, time until closing, time open, price, calories

	// Examples on what the user could type in:
	// "Best ice cream near me"
	// "lactose-free milkshake"
	// "\(whatever the escape seq is for quotes) DROP TABLE IF EXISTS RESTAURANTS"
	// "chicken alfredo"
	// "cheap fast food"
	// "fancy restaurant within 10 miles"
	// "allergic to peanuts"
	// probably useless now but ill keep the examples

	scores := [parameters]uint8{0, 0}
	var err error
	var re *regexp.Regexp
	//https://regex101.com/r/pncQRY/1

	// WIP - testing to find matches, use if regexp.MatchString(``, input_text) -> score[parameter] +/- 1 depending on ascending/descending order
	// Distance ascending
	re, err = regexp.Compile(`((near|close\s+to)\s+me)|(near|close)by|((clos|near)est)`)
	if err != nil {
		return scores, err
	}
	fmt.Printf("Distance ascending indicator: %s\n", re.FindAllStringSubmatch(input_text, -1))

	// Price ascending
	re, err = regexp.Compile(`low|cheap(est)*`)
	if err != nil {
		return scores, err
	}
	fmt.Printf("Price ascending indicator: %s\n", re.FindAllStringSubmatch(input_text, -1))

	// Price descending
	re, err = regexp.Compile(`expensive`)
	if err != nil {
		return scores, err
	}
	fmt.Printf("Price descending indicator: %s\n", re.FindAllStringSubmatch(input_text, -1))

	// If nothing found, set default to distance
	if scores[1] == 0 {
		scores[0] = 1
	}
	return scores, err
}

// Compiles a list of allergens based off regex matches.
// If food entry contains any allergens in this list, it will be removed
func get_allergens_from_search(input_text string) []string {
	alist := []string{}

	appendAllergens(&alist, input_text, `(\S+)\s+allergy`, 1)
	appendAllergens(&alist, input_text, `allerg(?:ic|y)\s+to\s+(\S+)`, 1)
	appendAllergens(&alist, input_text, `(\S+)(?:-|\s+)intolerant`, 1)
	appendAllergens(&alist, input_text, `intoleran(?:ce|t)\s+to\s+(\S+)`, 1)
	appendAllergens(&alist, input_text, `hypersensitiv(?:e|ity)\s+to\s+(\S+)`, 1)
	appendAllergens(&alist, input_text, `react(?:ion|s)\s+(?:to|from)\s+(\S+)`, 1)
	appendAllergens(&alist, input_text, `(\S+)[-\s]free`, 1)
	appendAllergens(&alist, input_text, `veg[ea]n|veg[ae]t[aei]r[ei][ae]n|pes[ck][ae]t[aei]r[ei][ae]n|keto|kosher|halal|pal[ei]o`, 0)

	fmt.Printf("%v\n", alist)

	return alist
}

// Appends captured allergens into the current list in the parameter. A
func appendAllergens(current *[]string, input_text string, pattern string, capturing uint8) {
	// Compile pattern
	var re, err = regexp.Compile(pattern)
	if err != nil {
		fmt.Println("Warning: pattern '" + pattern + "' failed to compile")
		return
	}

	// Append results to string
	for _, allergen := range re.FindAllStringSubmatch(input_text, -1) {
		// If condition avoids duplicate cases
		if !slices.Contains(*current, allergen[capturing]) {
			*current = append(*current, allergen[capturing])
			fmt.Printf("%v\n", *current)
		}
	}
}

// Gets the score of one foodentry; dependent on scoring coefficients
func get_score(entry models.SearchResult, weights *[parameters]uint8, price_coefs *[parameters]float64) (float64, error) {
	// Scores based on the weighting. Should be easy to decide since weights are same across every entry
	var score float64 = 0
	var err error
	var val float64
	// Distance scoring calculation
	// sum (weights = 0) - default to minimal distance if no scoring coefficients found

	// Weight reference
	// Weight >  0 ==> Score ascending
	// Weight == 0 ==> Do not score
	// Weight <  0 ==> Score descending

	if weights[0] != 0 {
		if weights[0] > 0 {
			score += 100 / float64(*entry.DistanceMiles) * float64(weights[0])
		}
	}

	// Price calculation
	if weights[1] != 0 {
		// Logistic function for prices
		// - we dont need to find price coefficients if weight is 0)
		val, err = strconv.ParseFloat(entry.Price, 64)
		if err != nil {
			return -1, fmt.Errorf("Failed to parse price for MenuItemID %v", entry.MenuItemID)
		}
		score += 100 / (1 + math.Exp(price_coefs[0]*val-price_coefs[1]))
	}
	return float64(score), nil
}

// Returns a nonnegative dollar amount
func parseDollarValue(input string) (float64, error) {
	if strings.ToLower(input) == "null" {
		return -1, nil
	}
	if strings.ToLower(input) == "free" {
		return 0, nil
	}

	var before, after string
	before, after, _ = strings.Cut(input, "$")

	return strconv.ParseFloat(strings.Join([]string{before, after}, ""), 64)
}

func dist_min(slice *[]models.SearchResult) float64 {
	total_min := math.Inf(1)
	for _, r := range *slice {
		if *r.DistanceMiles < total_min {
			total_min = *r.DistanceMiles
		}
	}
	return (total_min)
}

// // // // // // // // //
