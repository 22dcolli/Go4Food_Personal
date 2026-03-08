/*
   search.go

   Contributors: Keifer Buss
   Last modified: 07 Mar 2026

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
	"strings"
	"time"
)

// var *db/
const parameters = 6

var filters = models.FilterResponse{
	Message:  "Working",
	Distance: 5.0,
	Price:    12.34,
}
var allergens []string

type FoodEntry struct {
	name, restaurant string   // "hamburger" "chicken alfredo"
	link             string   // "https://www.whatever.com"
	rating           uint8    // "50" goes to "5.0", "32" to "3.2" etc
	time_open        uint16   // Ranges from 0-1439 minutes, corresponding to 00:00 to 23:59
	time_close       uint16   // Same with time open
	calories         uint16   // i seriously doubt any item has >65535 calories
	price            uint32   // in terms of cents, can be truncated down
	score            float32  // to sort
	distance         float64  // may need conversion metric?
	warnings         []string // allergens, dietary restrictions, etc
}

func main() {
	get_allergens("vegetarian vegan no yolk halal no eggs dairy-free intolerance to eggs no dairy or eggs lactose kosher keto no fish intolerant" +
		"soy-intolerant soy allergy no soy peanut allergy dairy free allergic to peanuts")

	print(median([]int{1, 2, 3, 4, 5, 6, 7, 8}))
	print(median([]int{7, 3, 4, 5, 6, 2, 1}))
	var c, _ = get_coefs(&[]int{1, 5, 3, 4, 6, 7, 8, 2}, false)
	fmt.Println(c)
	//ys =
}

// Obtains a sorted list of entries based on what the user searches for
func search(input_text string) error {
	// Validates and formats the string for security and easier parsing
	input_text = strings.ToValidUTF8(input_text, "")
	input_text = strings.ToLower(input_text)
	var err error
	// Pseudo code:

	// - Get database data (Requires database implementation)
	// - One database Query for in-memory list (RAM access vs. database query)
	entries := []FoodEntry{}

	// - Get allergens (by profile data or search query)
	allergens, err = get_allergens(input_text)
	if err != nil {
		return err
	}

	// - Exclude results based off filters, allergens
	entries = slices.DeleteFunc(entries, filter)
	entries = slices.DeleteFunc(entries, dietary_restrictions)

	// - Get scoring weights by parsing search terms
	score_weights, err := get_weights(input_text)
	if err != nil {
		return err
	}

	// - Score the rest of entries
	for i := range entries {
		entries[i].score = get_scores(entries[i], &score_weights)
	}

	// - Sort entries by score by parallel mergesorting or ORDER BY clause (may require benchmarking)
	//			Note: score differs between searches, so cache unsorted list because inserting values
	// 				  because inserting scores into db would require another db access
	// 				  (1 access to cache list then sort, 2 to insert score and then query by sorting)
	parallel_merge(&entries)

	// - Display sorted entries in front end (requires frontend call) (may be separated into different method)
	// RESULTING ENTRIES SHOULD NOT BE DELETED! They can be used for sorting by price, distance, etc
	//
	// But what happens when filters are reapplied?
	return nil
}

// Creates scoring weights based off of search parsing (using regex for now).
// ex. "cheap" adds weight to price (ascending), "near me" adds weight to distance (ascending)
func get_weights(input_text string) ([parameters]uint8, error) {
	// Ideally, we would want machine learning to determine strength of score based on:
	// proximity, ratings, time until closing, time open, price, calories
	// But we haven't received funding for it yet/plugged APIs yet, so we'll use regex here

	// Examples on what the user could type in:
	// "Best ice cream near me"
	// "lactose-free milkshake"
	// "\(whatever the escape seq is for quotes) DROP TABLE IF EXISTS RESTAURANTS"
	// "chicken alfredo"
	// "cheap fast food"
	// "fancy restaurant within 10 miles"
	// "allergic to peanuts"
	// probably useless now but ill keep the examples

	scores := [parameters]uint8{0, 0, 0, 0, 0, 0}
	var err error
	var re *regexp.Regexp
	//https://regex101.com/r/pncQRY/1

	// WIP - testing to find matches, use if regexp.MatchString(``, input_text) -> score[parameter] +/- 1 depending on ascending/descending order
	// TODO: Find
	// Distance ascending
	re, err = regexp.Compile(`(near|close\s+to)\s+me|(near|close)by`)
	if err != nil {
		return scores, err
	}
	fmt.Printf("Distance ascending indicator: %s\n", re.FindAllStringSubmatch(input_text, -1))

	// Ratings ascending
	re, err = regexp.Compile(`(best|greatest|highest)\s+(rated|reviewed)`)
	if err != nil {
		return scores, err
	}
	fmt.Printf("Ratings ascending indicator: %s\n", re.FindAllStringSubmatch(input_text, -1))

	// Time until closing ascending
	// What is meant by time? Longest open or time until close/open? might add another parameter
	re, err = regexp.Compile(`clos(es|ing)\s+(soon|short(ly)?|early)`)
	if err != nil {
		return scores, err
	}
	fmt.Printf("Time until closing ascending indicator: %s\n", re.FindAllStringSubmatch(input_text, -1))

	// Time until closing descending
	re, err = regexp.Compile(``)
	if err != nil {
		return scores, err
	}
	fmt.Printf("Time until closing descending indicator: %s\n", re.FindAllStringSubmatch(input_text, -1))

	// Open time ascending
	re, err = regexp.Compile(`exclusive`)
	if err != nil {
		return scores, err
	}
	fmt.Printf("Open time ascending indicator: %s\n", re.FindAllStringSubmatch(input_text, -1))

	// Open time descending
	re, err = regexp.Compile(``)
	if err != nil {
		return scores, err
	}
	fmt.Printf("Open time descending indicator: %s\n", re.FindAllStringSubmatch(input_text, -1))

	// Price ascending
	re, err = regexp.Compile(``)
	if err != nil {
		return scores, err
	}
	fmt.Printf("Price ascending indicator: %s\n", re.FindAllStringSubmatch(input_text, -1))

	// Price descending
	re, err = regexp.Compile(``)
	if err != nil {
		return scores, err
	}
	fmt.Printf("Price descending indicator: %s\n", re.FindAllStringSubmatch(input_text, -1))

	// Calories ascending
	re, err = regexp.Compile(`(non?|small|low)(-|\s+)calori(c|es?)|slim(ming)?`)
	if err != nil {
		return scores, err
	}
	fmt.Printf("Calories ascending indicator: %s\n", re.FindAllStringSubmatch(input_text, -1))

	// Calories descending
	re, err = regexp.Compile(`(great|high)(-|\s+)calori(c|es?)|fatty|fattening`)
	if err != nil {
		return scores, err
	}
	fmt.Printf("Calories descending indicator: %s\n", re.FindAllStringSubmatch(input_text, -1))

	// If nothing found, set default to distance
	if sum(&scores) == 0 {
		scores[0] = 1
	}
	return scores, err
}

// Compiles a list of allergens based off regex matches.
// If food entry contains any allergens in this list, it will be removed
func get_allergens(input_text string) ([]string, error) {
	alist := []string{}
	var err error = nil
	var re *regexp.Regexp

	// "No ____" may be a problematic string; leaving it out for now
	/*
		re, err = regexp.Compile(`no\s+(\S+)(?:\s+or\s+(\S+))*`)
		if err != nil {
			return alist, err
		}
		fmt.Printf("No [____]: %s\n", re.FindAllStringSubmatch(input_text, -1)) */

	re, err = regexp.Compile(`(?:(\S+)\s+allergy)|(?:allerg(?:ic|y)\s+to\s+(\S+))`)
	if err != nil {
		return alist, err
	}
	fmt.Printf("Allergic to: %s\n", re.FindAllStringSubmatch(input_text, -1))

	re, err = regexp.Compile(`(?:(\S+)(?:-|\s+)intolerant)|(?:intoleran(?:ce|t)\s+to\s+(\S+))|(?:(\S+)[-\s]free)`)
	if err != nil {
		return alist, err
	}
	fmt.Printf("Intolerant: %s\n", re.FindAllStringSubmatch(input_text, -1))

	re, err = regexp.Compile(`veg[ea]n|veg[ae]t[aei]r[ei][ae]n|pes[ck][ae]t[aei]r[ei][ae]n|keto|kosher|halal|pal[ei]o`)
	if err != nil {
		return alist, err
	}
	fmt.Printf("Restrictions: %s\n", re.FindAllStringSubmatch(input_text, -1))

	// "no peanuts or lactose"
	// "allergic to peanuts"
	// "lactose-intolerant" "lactose intolerant"

	return alist, err
}

// Gets the score of one foodentry; dependent on scoring coefficients
func get_scores(entry FoodEntry, weights *[parameters]uint8) float32 {
	// Scores based on the weighting. Should be easy to decide since weights are same across every entry
	var score float32 = 0
	// Distance scoring calculation
	// sum (weights = 0) - default to minimal distance if no scoring coefficients found

	if weights[0] != 0 || sum(weights) == 0 {
		score += 100 / float32(entry.distance) * float32(weights[0])
	}

	// Ratings calculation
	if weights[1] != 0 {
		score += 100 * (float32(entry.rating) / 50) * float32(weights[1])
	}

	// Time calculation
	if weights[2] != 0 {
		// Check if 24-hour open -- if open 24h, don't need to calculate time before closing and/or opening
		if entry.time_close != entry.time_open {
			var t = time.Now() // Multiple time.now calls may result in different values
			var min uint16 = uint16(t.Minute() + 60*t.Hour())
			// Need to think about this if condition
			// TODO: Consider score for teme
			// 0 - just closed, time until open?
			// 100 - just opened, time until close?
			min += 1
		} else {
			score += 100
		}
	}

	// Price calculation
	if weights[3] != 0 {
		// Might determine logistic model for calories - see process below
	}

	// Calorie calculation
	if weights[4] != 0 {
		// Logistic function for calories
		// TODO:
		// Obtain sample points
		/*
			create list samples
			append calorie counts to samples
			get median and third quartile of samples
			obtain linear constants of logistic function using sample median and third quartile points
			plug constants into linear function, use for
			(These should be calculated after all entries are excluded and scoring weights have been added
			- we dont need to do this work if weighting coefficient is 0)
		*/
		var a = float64(4)       // placeholder val
		var cal_med uint16 = 500 // placeholder val
		score += 100 * float32(1/(1+(a/float64(cal_med))*math.Exp(float64(entry.calories-cal_med)))) * float32(weights[4])
	}

	return score
}

// Definitely a better way to do this -- I'll look at documentation later
func sum(mylist *[parameters]uint8) uint16 {
	var s uint16 = 0
	for i := range mylist {
		s += uint16(i)
	}
	return s
}

// DeleteFunc functions //
func filter(e FoodEntry) bool {
	// Template for filters to connect from frontend
	if filters.Distance != 0 && e.distance < filters.Distance {
		return true
	}
	if filters.Price != 0 && e.price < uint32(filters.Price) {
		return true
	}

	return false
}

func dietary_restrictions(e FoodEntry) bool {
	// removes foodentry from list depending on if allergens
	// or dietary restrictions collected are found in each food entry
	return false
}

// // // // // // // // //
