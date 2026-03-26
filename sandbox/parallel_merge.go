/*
	References:
   - https://go.dev/doc/tutorial/getting-started
   - https://devhints.io/go
   - https://pkg.go.dev/fmt
   - https://stackoverflow.com/questions/14155122/how-to-call-function-from-another-file-in-go
   - https://go.dev/tour/concurrency
   - https://go.dev/tour/moretypes
*/

// NOTE: To run everything in backend, do "go run *.go" in the terminal at CWD

package main

import (
	"fmt"
	"math"
	"models/models"
	"sync"
)

// Apply parallel mergesort to SearchResults using one metric
// Metrics include distance, score, and price.
// The methodology is to obtain a list of the metric values from each entry and get the sorted position.
// Then, use the positions to sort the list of search results.
// For information about scoring, see search.go
func sort_entry_by(slice *[]models.SearchResult, metric string) error {
	// Values of each metric
	nums := []float64{}

	// Append selected metric value of each entry to nums
	switch metric {
	case "score":
		for _, s := range *slice {
			nums = append(nums, s.MatchScore)
		}

	case "price":
		// Needs extra care here since we're parsing floats from each string entry -- see search.go for parseDollarValue
		var temp_price float64
		var err error
		for _, p := range *slice {
			temp_price, err = parseDollarValue(p.Price)
			if err != nil {
				fmt.Printf("Error: Price %s cannot be parsed\n", p.Price)
				nums = append(nums, math.Inf(1))
			} else {
				nums = append(nums, temp_price)
			}
		}

	case "distance":
		for _, d := range *slice {
			nums = append(nums, *d.DistanceMiles)
		}

	default:
		return fmt.Errorf("Invalid sorting metric")
	}

	// Here, we want to get positions from the list of metric values. We defer to parallel_merge for this
	new_slice := []models.SearchResult{}
	fmt.Printf("nums: %v\n", nums)
	var positions []int = parallel_merge(&nums)

	// Append the sorted positions into the new slice
	for _, value := range positions {
		new_slice = append(new_slice, (*slice)[value])
	}

	// Set the slice to the new sorted slice
	copy(*slice, new_slice)

	/* Test if pointers are true
	if metric == "distance" {
		for _, value := range *slice {
			fmt.Printf("%v\n", *value.DistanceMiles)
		}
	} */

	// Final test print
	// fmt.Printf("%v\n", *slice)

	return nil
}

// Planned parallel merge-sort algorithm, basic testing involved while I figure this out
func parallel_merge(slice *[]float64) []int {

	// Added iterative approach here; apt for parallelization
	slicelen := uint8(len(*slice))
	positions := []int{}

	for index := range *slice {
		positions = append(positions, index)
	}
	fmt.Printf("%v\n", positions)

	pos, step, r := uint8(0), uint8(2), uint8(0)
	var countdown sync.WaitGroup
	var paramutex sync.Mutex
	for step < slicelen {
		pos = 0
		println(slicelen / step)
		for range slicelen / step {
			// Start threads Here (tmerge calls)
			countdown.Add(1)
			go func() {
				paramutex.Lock()
				r = pos + step - 1
				var store_l, store_r uint8 = pos, r
				pos += step
				paramutex.Unlock()
				//println("new params: ", store_l, (store_l+store_r)/2, store_r)
				defer countdown.Done()
				tmerge(slice, &positions, store_l, (store_l+store_r)/2, store_r)
			}()
		}
		// Also start one below (cut off by stringlen)
		// fmt.Printf("interval: %d, step/2 val: %d\n", slicelen-1-pos, step/2)

		countdown.Wait()
		// println("a: ", step/2, " b: ", slicelen-1-pos)
		if step/2 <= slicelen-1-pos {
			tmerge(slice, &positions, pos, pos+step/2-1, slicelen-1)
		}

		// fmt.Printf("slice after step %d: %v\n", step, *slice)
		step *= 2
	}
	// Once all threads finish, complete final pass through in one go
	tmerge(slice, &positions, 0, step/2-1, slicelen-1)
	fmt.Printf("slice: %v\n", *slice)

	return positions
}

// Basic thread example
func tsays(val int) {
	for range 1 {
		fmt.Println("Hello from thread ", val)
	}
}

// Reused from merge.go; recursive cases aren't used
func tmerge(slice *[]float64, positions *[]int, left uint8, center uint8, right uint8) {
	//fmt.Printf("Left: %d, middle: %d, right: %d\n", left, center, right)
	var length uint8 = (right - left + 1)

	// Trivial cases
	if (length) <= 1 {
		return
	} else if (length) == 2 {
		if (*slice)[left] > (*slice)[right] {
			(*slice)[left], (*slice)[right] = (*slice)[right], (*slice)[left]
			(*positions)[left], (*positions)[right] = (*positions)[right], (*positions)[left]
		}
		//fmt.Printf("New list: %v\n", (*slice))
		return
	}

	// Merging sorted halves together
	var leftIter uint8 = left
	var rightIter uint8 = center + 1
	newlist := []float64{}
	newpos := []int{}
	for leftIter <= center {
		// Go evalutates the LHS first so no need to worry about OOB error in RHS
		if rightIter > right || (*slice)[leftIter] < (*slice)[rightIter] {
			newlist = append(newlist, (*slice)[leftIter])
			newpos = append(newpos, (*positions)[leftIter])
			leftIter++
		} else {
			newlist = append(newlist, (*slice)[rightIter])
			newpos = append(newpos, (*positions)[rightIter])
			rightIter++
		}
		//fmt.Printf("newlist: %v\n", newlist)
	}
	for rightIter <= right {
		newlist = append(newlist, (*slice)[rightIter])
		newpos = append(newpos, (*positions)[rightIter])
		rightIter++
		//fmt.Printf("newlist: %v\n", newlist)
	}

	// Set piece of list as new list
	for i := range length {
		(*slice)[left+i] = newlist[i]
		(*positions)[left+i] = newpos[i]
	}
	//fmt.Printf("slice: %v\n", (*slice))
	//fmt.Printf("positions: %v\n", (*positions))
}
