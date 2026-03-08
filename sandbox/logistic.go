/*
   regression.go

   Contributors: Keifer Buss
   Last modified: 07 Mar 2026


   REFERENCES
   Packages
   - https://go.dev/doc/tutorial/generics
   - https://go.dev/tour/moretypes/17
*/

// \ln\left(\frac{1}{y}-1\right)=bx+c
// How should we fix a line?
// max, median

package main

import (
	"errors"
	"fmt"
	"math"
	"slices"
)

type Number interface {
	int | float64
}

var MAX_REF = y_value(1.0)
var MED_REF = y_value(0.5)

func y_value[N Number](n N) float64 {
	return math.Log(1/float64(n) - (1 - math.Pow(1/float64(2), 7)))
}

func sumlist[N Number](nums *[]N) N {
	if len(*nums) <= 0 {
		return 0
	}
	var v N
	for _, n := range *nums {
		v += n
	}
	return v
}

func median[N Number](nums []N) float64 {
	slices.Sort(nums)
	var midindex int = len(nums) / 2
	if len(nums)%2 == 0 {
		return float64(nums[midindex-1]+nums[midindex]) / 2
	}
	return float64(nums[midindex])
}

// Least squares error linear regression
// Returns intercept and slope coefficients
func get_coefs[N Number](nums *[]N, positivedir bool) ([2]float64, error) {

	if len(*nums) <= 1 {
		return [2]float64{}, errors.New("Length of nums is less than 2")
	}
	var n1_max float64
	if positivedir {
		n1_max = float64(slices.Max(*nums)) // Score 100
	} else {
		n1_max = float64(slices.Min(*nums)) // Score 100
	}
	fmt.Printf("Max: %v", n1_max)
	var n2_med = median(*nums) // Score 50

	fmt.Println(n1_max, n2_med)
	coefs := [2]float64{}
	coefs[0] = (MAX_REF - MED_REF) / (n1_max - n2_med)
	coefs[1] = MAX_REF - coefs[0]*n1_max

	return coefs, nil
}
