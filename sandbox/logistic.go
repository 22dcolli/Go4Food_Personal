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

// Reference curve points at scores 25, 50, 75, and 100
var DEF_REF = y_value(0.5)
var YREF = []float64{y_value(0.75), y_value(0.25), y_value(1), y_value(0)}

// Returns the transformed y value of a score input 0-1 (i.e., 0-100)
func y_value[N Number](n N) float64 {
	// n = 0 and n = 1 have undefined values; for extremes, use sufficiently close points
	if n <= 0 {
		return math.Log(1/math.Pow(1/float64(2), 7) - 1)
	} else if n >= 1 {
		return math.Log(math.Pow(1/float64(2), 7))
	}
	return math.Log(1/float64(n) - 1)
}

// Auxiliary sum list function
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
func get_coefs[N Number](nums []N) ([parameters]float64, error) {
	// Initialize coefficients
	coefs := [parameters]float64{0, 0}

	var N1_REF, N2_REF float64

	nums = slices.DeleteFunc(nums, func(k N) bool {
		return k < N(0)
	})

	// Base: length of dataset <= 1 (i.e., max == median)
	if len(nums) < 3 {
		return coefs, errors.New("Length of nums is less than 3")
	}

	slices.Sort(nums) // This will be used later

	// Check right away if data is identical
	if nums[0] == nums[len(nums)-1] {
		fmt.Println("Warning: data distribution is identical")
		return [2]float64{0, 0}, nil
	}

	// Obtain median of dataset (score 50)
	// Did not consider average; small dataset may be heavily skewed by outliers
	var n2 float64
	var n2_index int = (len(nums) - 1) / 2
	if len(nums)%2 == 0 {
		n2 = float64((nums[n2_index] + nums[n2_index+1])) / 2
	} else {
		n2 = float64(nums[n2_index])
	}

	// If median is identical to extreme, use extreme y reference point instead
	switch n2 {
	case float64(nums[0]):
		N2_REF = YREF[3]
	case float64(nums[len(nums)-1]):
		N2_REF = YREF[2]
	default:
		N2_REF = DEF_REF
	}

	// These are the reference points we will try
	// If all of these are the same value-wise data is exactly the same
	// 3rd quartile, 1st quartile, max val, min val
	var n1_index int = -1
	var xtr_indices = [4]int{(n2_index + len(nums) - 1) / 2, n2_index / 2, len(nums) - 1, 0}
	for index, val := range xtr_indices {
		// Case if index is same (gets same point) or value is same (div by 0) - skip
		if xtr_indices[index] == n2_index || float64(nums[val]) == n2 {
			fmt.Printf("Same points\n")
			fmt.Printf("extreme index: %d, extreme value: %g, median index: %d, median value: %g\n",
				xtr_indices[index], float64(nums[val]), n2_index, n2)
			continue
		}
		// Valid reference point - get logistics
		fmt.Printf("Found valid point at quartile %d\n", [4]byte{3, 1, 4, 0}[index])
		var temp_index int = index
		if index < 2 && (val == xtr_indices[index+2] || float64(nums[val]) == float64(xtr_indices[index+2])) {
			temp_index += 2
		}
		n1_index = xtr_indices[temp_index]
		N1_REF = YREF[temp_index]
		fmt.Printf("Old index: %d; new index: %d\n", index, temp_index)
		break
	}

	// Divide by zero case (just in case)
	if n1_index < 0 {
		fmt.Println("Warning: data distribution is identical")
		return [2]float64{0, 0}, nil
	}

	// Obtain quartile of dataset depending on direction (score 75 if non extreme, else 100)
	// Remember, nums is sorted at this point
	var n1 float64 = float64(nums[n1_index])

	//fmt.Printf("Quartile index: %v, median index: %v\n", n1_index, n2_index)
	//fmt.Printf("Quartile value: %v, median value: %v\n", n1, n2)

	// Obtain coefficients of dataset based on 0-100 logistic scoring
	coefs[0] = (N1_REF - N2_REF) / (n1 - n2)
	coefs[1] = N1_REF - coefs[0]*n1

	return coefs, nil
}
