package sandbox

import (
	"regexp"
	"strings"
)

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
	var v_input string = format(input_text)
	allergens := []string{}
	print(v_input)
	print(allergens)
	return
}

func format(input_text string) string {
	var output string = strings.ToValidUTF8(input_text, "") // input validation
	output = strings.ToLower(input_text)                    // make all lowercase to make regex easier

	return output
}

func score(input_text string) [4]uint8 {
	// Ideally, we would want machine learning to determine strength of score based on:
	// proximity, ratings, time, price
	// But we haven't received funding for it yet/plugged APIs yet, so we'll use regex here

	scores := [4]uint8{0, 0, 0, 0}

	return scores
}

func get_allergens(input_text string) []string {
	alist := []string{}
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
