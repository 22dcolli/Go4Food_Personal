package main

import "models/models"

var mile1 float64 = 1.2
var mile2 float64 = 0.5
var mile3 float64 = 0.3
var mile4 float64 = 0.6
var mile5 float64 = 0.89

var my_entries []models.SearchResult = []models.SearchResult{
	{
		Name:          "T",
		Price:         "1.23",
		Allergens:     []string{"Dairy, Soy"},
		DietaryTags:   []string{""},
		DistanceMiles: &mile1,
		MatchScore:    0,
	},
	{
		Name:          "D",
		Price:         "2.35",
		Allergens:     []string{"Dairy, Soy"},
		DietaryTags:   []string{""},
		DistanceMiles: &mile2,
		MatchScore:    0,
	},
	{
		Price:         "$3.55",
		Allergens:     []string{"Fish"},
		DietaryTags:   []string{"Gluten-Free"},
		DistanceMiles: &mile3,
		MatchScore:    0,
	},
	{
		Price:         "$2.89",
		Allergens:     []string{"Dairy"},
		DietaryTags:   []string{""},
		DistanceMiles: &mile4,
		MatchScore:    0,
	},
	{
		Price:         "1.80",
		Allergens:     []string{""},
		DietaryTags:   []string{""},
		DistanceMiles: &mile5,
		MatchScore:    0,
	},
	{
		Price:         "3.28",
		Allergens:     []string{""},
		DietaryTags:   []string{""},
		DistanceMiles: &mile2,
		MatchScore:    0,
	},

	{
		Price:         "",
		Allergens:     []string{""},
		DietaryTags:   []string{""},
		DistanceMiles: &mile5,
		MatchScore:    0,
	},
}
