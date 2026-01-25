/*
   parallel_merge.go

   Contributors: Keifer Buss
   Last modified: 25 Jan 2026

   TODO:
   - Add random test cases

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
)

func main() {
	fmt.Println("Hello, world!")
	toSort := []uint8{88, 38, 12, 3, 2, 68, 1, 25, 5, 4, 11, 10, 27, 6, 7, 9, 8, 0}
	mergeSort(&toSort, 0, uint8((len(toSort)-1)/2), uint8(len(toSort)-1))
	// Go is 0-indexed
	fmt.Printf("List: %v\n", toSort)
	//parallel_merge(&toSort)
	fmt.Printf("Split list: %v\n", split(15))
}

// Planned parallel merge-sort algorithm, basic testing involved while I figure this out
func parallel_merge(slice *[]uint8) {
	/* The initial idea is to keep one master thread that controls all the other threads.
	While it would be easy to implement a thread per recursive call, it would also create
	way too many threads waiting on each other. The master thread will ensure that each thread
	is mutually exclusive in the slice (i.e. no overlapping). This will involve an iterative approach
	similar to Algorithms */
	// [0 2 4 6 8 10 12 14]
	// [0 4 8 12]
	// [0 8]
	// [0]
	c := make(chan int)
	go tsays(1, c)
	go tsays(2, c)
	go tsays(3, c)
	for range 30 {
		fmt.Printf("Hello I am thread %d\n", <-c)
	}
}

// Test function to organize lists for parallel mergesorting
func split(l uint8) []uint8 {
	a := make([]uint8, 0)
	for i := uint8(0); i < l; i += 2 {
		a = append(a, i)
	}
	fmt.Printf("New list: %v\n", a)
	b := make([]uint8, 0)
	for len(a) > 1 {
		copy(b, a)
		for i := 0; i < len(a); i += 2 {
			b = append(b, a[i])
		}
		a = b
		b = nil
		fmt.Printf("New list: %v\n", a)
	}
	return a
}

// Basic thread example
func tsays(val int, c chan int) {
	for range 10 {
		c <- val
	}
}

// Reused from merge.go; recursive cases aren't used
func tmerge(slice *[]uint8, left uint8, center uint8, right uint8) {
	// fmt.Printf("Left: %d, middle: %d, right: %d\n", left, center, right)
	var length uint8 = (right - left + 1)

	// Trivial cases
	if (length) <= 1 {
		return
	} else if (length) == 2 {
		if (*slice)[left] > (*slice)[right] {
			(*slice)[left], (*slice)[right] = (*slice)[right], (*slice)[left]
		}
		fmt.Printf("New list: %v\n", (*slice))
		return
	}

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
