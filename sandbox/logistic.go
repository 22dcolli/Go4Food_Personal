/*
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
	uint8 | int | float64
}

// ln 1/0 is undefined, used 1/128
var MED_REF = y_value(0.5)
var YREF = []float64{y_value(0.75), y_value(0.25), y_value(1.0), y_value(math.Pow(1/float64(2), 7))}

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

// Returns intercept and slope coefficients based on quartile points
// Uses 0-100 logistic scoring based on relatively normal distribution of dataset
func get_coefs[N Number](nums []N, positivedir bool) ([parameters]float64, error) {
	// Initialize coefficients
	coefs := [parameters]float64{0, 0}

	var XTR_REF float64

	nums = slices.DeleteFunc(nums, func(k N) bool {
		return k < N(0)
	})

	// Base: length of dataset <= 1 (i.e., max == median)
	if len(nums) < 3 {
		return coefs, errors.New("Length of nums is less than 3")
	}

	slices.Sort(nums) // This will be used later
	//fmt.Printf("%v\n", nums)
	//fmt.Printf("%v\n", (len(nums) - 1))

	// Obtain median of dataset (score 50)
	// Did not consider average; small dataset may be heavily skewed by outliers
	var n2_med float64
	var med_index int = (len(nums) - 1) / 2
	if len(nums)%2 == 0 {
		n2_med = float64((nums[med_index] + nums[med_index+1])) / 2
	} else {
		n2_med = float64(nums[med_index])
	}

	// These are the reference points we will try
	// If all of these are the same value-wise data is exactly the same
	// 3rd quartile, 1st quartile, max val, min val
	var qrt_index int = -1
	var xtr_indices = [4]int{(med_index + len(nums) - 1) / 2, med_index / 2, 0, len(nums) - 1}
	for index, val := range xtr_indices {
		// Case if index is same (gets same point) or value is same (div by 0) - skip
		if xtr_indices[index] == med_index || float64(nums[val]) == n2_med {
			continue
		}
		// Valid reference point - get logistics
		if index < 2 {
			// Quartile
			if val == xtr_indices[index+2] || float64(nums[val]) == float64(xtr_indices[index+2]) {
				// Case when quartile is equivalent to extreme
				qrt_index = xtr_indices[index+2]
				XTR_REF = YREF[index+2]
			} else {
				qrt_index = xtr_indices[index]
				XTR_REF = YREF[index]
			}
		} else {
			// Max or min
			XTR_REF = YREF[index]
		}
	}

	// Divide by zero case
	if qrt_index < 0 {
		fmt.Println("Warning: data distribution is identical")
		return [2]float64{0, 0}, nil
	}

	// Obtain quartile of dataset depending on direction (score 75 if non extreme, else 100)
	// Remember, nums is sorted at this point
	var n1_xtr float64 = float64(nums[qrt_index])

	fmt.Printf("Quartile index: %v, median index: %v\n", qrt_index, med_index)
	fmt.Printf("Quartile value: %v, median value: %v\n", n1_xtr, n2_med)

	// Store x_1 - x_0 for multiple uses
	var denominator = n1_xtr - n2_med

	// Obtain coefficients of dataset based on 0-100 logistic scoring
	if qrt_index == 0 || qrt_index == len(nums)-1 {
	}

	coefs[0] = (XTR_REF - MED_REF) / denominator
	coefs[1] = XTR_REF - coefs[0]*n1_xtr

	return coefs, nil
}
