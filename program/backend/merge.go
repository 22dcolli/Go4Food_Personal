// Code from https://go.dev/doc/tutorial/getting-started

/*
   merge.go
   Getting familiar with the Go programming language by designing a mergesort algorithm.
   This should be expanded for parallel mergesort in parallel_merge.go.

   Contributors: Keifer Buss
   Last modified: 24 Jan 2026

   TODO:
   - Add random test cases

   References:
   - https://devhints.io/go
   - https://pkg.go.dev/fmt
*/

package main

import (
	"fmt"
)

func main() {
	fmt.Println("Hello, world!")
	toSort := []uint8{88, 12, 3, 2, 68, 1, 25, 5, 4, 11, 10, 6, 7, 9, 8, 0}
	mergeSort(&toSort, 0, uint8((len(toSort)-1)/2), uint8(len(toSort)-1))
	// Go is 0-indexed
	fmt.Printf("List: %v\n", toSort)
}

// In-place merge sort
func mergeSort(slice *[]uint8, left uint8, center uint8, right uint8) {
	// fmt.Printf("Left: %d, middle: %d, right: %d\n", left, center, right)
	var length uint8 = (right - left + 1)

	// Trivial cases
	if (length) <= 1 {
		return
	} else if (length) == 2 {
		if (*slice)[left] > (*slice)[right] {
			(*slice)[left], (*slice)[right] = (*slice)[right], (*slice)[left]
		}
		// fmt.Printf("New list: %v\n", (*slice))
		return
	}

	// Recursive calls that split lists in half
	mergeSort(slice, left, (left+center)/2, center)
	mergeSort(slice, center+1, (right+center+1)/2, right)

	// Merging sorted halves together
	var leftIter uint8 = left
	var rightIter uint8 = center + 1
	newlist := []uint8{}
	for leftIter <= center {
		// Go evalutates the LHS first so no need to worry about OOB error in RHS
		if rightIter > right || (*slice)[leftIter] < (*slice)[rightIter] {
			newlist = append(newlist, (*slice)[leftIter])
			leftIter++
		} else {
			newlist = append(newlist, (*slice)[rightIter])
			rightIter++
		}
		// fmt.Printf("newlist: %v\n", newlist)
	}
	for rightIter <= right {
		newlist = append(newlist, (*slice)[rightIter])
		rightIter++
		// fmt.Printf("newlist: %v\n", newlist)
	}

	// Set piece of list as new list
	for i := range length {
		(*slice)[left] = newlist[i]
		// fmt.Printf("slice: %v\n", (*slice))
		left++ // So we don't do (left + i) every time
	}
}
