package main

import "models/models"

var mile1 float64 = 1.2
var mile2 float64 = 0.8
var mile3 float64 = 5.9
var mile4 float64 = 12.3
var mile5 float64 = 3.4

var my_entries []models.SearchResult = []models.SearchResult{
	{
		Price:         "$4.50",
		Allergens:     []string{"Dairy, Soy"},
		DietaryTags:   []string{""},
		DistanceMiles: &mile1,
		MatchScore:    0,
	},
	{
		Price:         "$6.00",
		Allergens:     []string{"Dairy, Soy"},
		DietaryTags:   []string{""},
		DistanceMiles: &mile2,
		MatchScore:    0,
	},
	{
		Price:         "$5.00",
		Allergens:     []string{"Fish"},
		DietaryTags:   []string{"Gluten-Free"},
		DistanceMiles: &mile3,
		MatchScore:    0,
	},
	{
		Price:         "$7.00",
		Allergens:     []string{"Dairy"},
		DietaryTags:   []string{""},
		DistanceMiles: &mile4,
		MatchScore:    0,
	},
	{
		Price:         "$15.00",
		Allergens:     []string{""},
		DietaryTags:   []string{""},
		DistanceMiles: &mile5,
		MatchScore:    0,
	},

	{
		Price:         "null",
		Allergens:     []string{""},
		DietaryTags:   []string{""},
		DistanceMiles: &mile2,
		MatchScore:    0,
	},

	{
		Price:         "$12.34",
		Allergens:     []string{""},
		DietaryTags:   []string{""},
		DistanceMiles: &mile5,
		MatchScore:    0,
	},
}
