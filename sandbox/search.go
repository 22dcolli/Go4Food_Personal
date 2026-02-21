/*
   search.go

   Contributors: Keifer Buss
   Last modified: 21 Feb 2026

   TODO:
   - Implement pseudocode (so like everything)

   References:
   - https://pkg.go.dev/strings
   - https://pkg.go.dev/regexp
   - https://pkg.go.dev/time#Time.Format
   - https://go.dev/tour/moretypes/1
   - https://go.dev/doc/tutorial/database-access
   - https://regex101.com
*/

package main

import (
	"fmt"
	"math"
	"regexp"
	"strings"
	"time"
)

//var *db/

type FoodEntry struct {
	name, restaurant string   // "hamburger" "chicken alfredo"
	link             string   // "https://www.whatever.com"
	rating           uint8    // "50" goes to "5.0", "32" to "3.2" etc
	time_open        uint16   // Ranges from 0-1439 minutes, corresponding to 00:00 to 23:59
	time_close       uint16   // Same with time open
	score            uint16   // to sort
	calories         uint16   // i seriously doubt any item has >65535 calories
	price            uint32   // in terms of cents, can be truncated down
	distance         float32  // may need conversion metric?
	warnings         []string // allergens, dietary restrictions, etc
}

func main() {
	var t = time.Now()
	println("My time is " + t.Format(time.TimeOnly))
	println("Hours: " + fmt.Sprint(t.Hour()) + "; Minutes: " + fmt.Sprint(t.Minute()))
	println("Total number of minutes: " + fmt.Sprint(60*t.Hour()+t.Minute()))
}

// Obtains a sorted list of entries based on what the user searches for
func search(input_text string) {
	format(input_text)
	// Pseudo code:
	// - Get filters (Requires state of filters in frontend (i.e., need frontend call))
	// - Get database data (Requires database implementation)
	// - One database Query for in-memory list (RAM access vs. database query)
	entries := []FoodEntry{}

	// - Get allergens (by profile data or search query)
	allergens := get_allergens(input_text)

	// - Exclude results based off filters, allergens
	dietary_restrictions(&entries, &allergens)

	// - Get scoring weights by parsing search terms
	score_weights := get_weights(input_text)

	// - Score the rest of entries
	for i := range entries {
		entries[i].score = get_score(entries[i], &score_weights)
	}

	// - Sort entries by score by parallel mergesorting or ORDER BY clause (may require benchmarking)
	//			Note: score differs between searches, so cache unsorted list because inserting values
	// 				  because inserting scores into db would require another db access
	// 				  (1 access to cache list then sort, 2 to insert score and then query by sorting)

	// TODO: find a way to sort modify mergesort to account for data struct
	//parallel_merge(&scores)

	// - Display sorted entries in front end (requires frontend call) (may be separated into different method)
	// RESULTING ENTRIES SHOULD NOT BE DELETED! They can be used for sorting by price, distance, etc
	//
	// But what happens when filters are reapplied?
}

// Parses what the user actually wants from the search bar.
// Examples on what the user could type in:
// "Best ice cream near me"
// "lactose-free milkshake"
// "\(whatever the escape seq is for quotes) DROP TABLE IF EXISTS RESTAURANTS"
// "chicken alfredo"
// "cheap fast food"
// "fancy restaurant within 10 miles"
// "allergic to peanuts"
func parse(input_text string) {
	format(input_text)
}

// Validates and formats the string for security and easier parsing
func format(input_text string) {
	input_text = strings.ToValidUTF8(input_text, "")
	input_text = strings.ToLower(input_text)
}

// Creates scoring weights based off of search parsing (using regex for now).
// ex. "cheap" adds weight to price (ascending), "near me" adds weight to distance (ascending)
func get_weights(input_text string) [5]uint8 {
	// Ideally, we would want machine learning to determine strength of score based on:
	// proximity, ratings, time, price, calories
	// But we haven't received funding for it yet/plugged APIs yet, so we'll use regex here

	scores := [5]uint8{1, 0, 0, 0, 0}

	return scores
}

// Compiles a list of allergens based off regex matches.
// If food entry contains any allergens in this list, it will be removed
func get_allergens(input_text string) []string {
	alist := []string{}
	// This should probably be separated for easier substring access but this is a later thing
	var re = regexp.MustCompile(`(no\s+(\S+)(\s+or\s+(\S+))*)|(allerg(ic|y)\s+to\s+(\S+))|(\S+\s+allergy)|(\S+(-|\s+)intolerant)`)
	re.FindAllStringSubmatch(input_text, 1)
	// re.MatchString(input_text)
	// https://regex101.com/r/1rnQiY/1
	// (no\s+(\S+)(\s+or\s+(\S+))*)|(allerg(ic|y)\s+to\s+(\S+))|(\S+\s+allergy)|(\S+(-|\s+)intolerant)
	// "no peanuts or lactose"
	// "allergic to peanuts"
	// "lactose-intolerant" "lactose intolerant"

	return alist
}

func dietary_restrictions(entries *[]FoodEntry, restrictions *[]string) {
	// removes foodentry from list depending on if allergens
	// or dietary restrictions collected are found in each food entry
}

func get_score(entry FoodEntry, weights *[5]uint8) uint16 {
	// Scores based on the weighting. Should be easy to decide since weights are same across every entry
	var score float32 = 0
	score += 100 / float32(entry.distance) * float32(weights[0])
	score += 100 * (float32(entry.rating) / 50) * float32(weights[1])
	if entry.time_close != entry.time_open {
		var t = time.Now() // Multiple time.now calls may result in different values
		var min uint16 = uint16(t.Minute() + 60*t.Hour())
		// Need to think about this if condition
		if entry.time_close < min && min < entry.time_open+1440 {
			// like whatever
		} else {
			// whatever 2
		}
	} else {
		score += 100
	}
	var food_ave uint16 = 0 // ?
	// Logistic function for calories
	score += 100 * float32(1/(1+(4/float64(food_ave))*math.Exp(float64(entry.calories-food_ave)))) * float32(weights[4])
	return 0
}
