/*
   parallel_merge.go

   Contributors: Keifer Buss
   Last modified: 31 Jan 2026

   TODO:
   - Add the parallel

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
	"sync"
)

/* func main() {
	fmt.Println("Hello, world!")
	toSort := []uint8{107, 4, 3, 12, 11, 16, 15, 23, 20, 19, 37, 0, 1, 6, 5, 17, 1, 8, 7, 18, 10, 9, 2, 24, 3, 13, 14, 26}
	parallel_merge(&toSort)
	// Go is 0-indexed
	fmt.Printf("Sorted list: %v\n", toSort)
	//parallel_merge(&toSort)
} */

// Planned parallel merge-sort algorithm, basic testing involved while I figure this out
func parallel_merge(slice *[]uint8) {
	/* The initial idea is to keep one master thread that controls all the other threads.
	While it would be easy to implement a thread per recursive call, it would also create
	way too many threads waiting on each other. This will involve an iterative approach
	similar to Algorithms */

	// Added iterative approach here; apt for parallelization
	slicelen := uint8(len(*slice))
	pos, step, r := uint8(0), uint8(2), uint8(0)
	for step < slicelen {
		pos = 0
		for pos < slicelen-step {
			r = pos + step - 1
			// Start threads Here (tmerge calls)
			tmerge(slice, pos, (pos+r)/2, r)
			fmt.Printf("slice: %v\n", *slice)
			pos += step
		}
		// Also start one below (cut off by stringlen)
		// fmt.Printf("interval: %d, step/2 val: %d\n", slicelen-1-pos, step/2)

		// OMG I can't believe I figured this out!! DO NOT TOUCH BELOW
		if step/2 < slicelen-1-pos {
			tmerge(slice, pos, pos+step/2-1, slicelen-1)
		}
		// DANGER ZONE ABOVE //

		// fmt.Printf("slice: %v\n", *slice)
		step *= 2
	}
	// Once all threads finish, complete final pass through in one go
	tmerge(slice, 0, step/2-1, slicelen-1)
	fmt.Printf("slice: %v\n", *slice)

	/* c := make(chan int)
	go tsays(1, c)
	go tsays(2, c)
	go tsays(3, c)
	*/
	var countdown sync.WaitGroup
	for i := 0; i < 3; i++ {
		countdown.Add(1)
		go func() {
			defer countdown.Done()
			tsays(i)
		}()
	}
	countdown.Wait()
	println("All done")
}

// Basic thread example
func tsays(val int) {
	for range 10 {
		fmt.Println("Hello from thread ", val)
	}
}

// Reused from merge.go; recursive cases aren't used
func tmerge(slice *[]uint8, left uint8, center uint8, right uint8) {
	fmt.Printf("Left: %d, middle: %d, right: %d\n", left, center, right)
	var length uint8 = (right - left + 1)

	// Trivial cases
	if (length) <= 1 {
		return
	} else if (length) == 2 {
		if (*slice)[left] > (*slice)[right] {
			(*slice)[left], (*slice)[right] = (*slice)[right], (*slice)[left]
		}
		//fmt.Printf("New list: %v\n", (*slice))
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
		fmt.Printf("newlist: %v\n", newlist)
	}
	for rightIter <= right {
		newlist = append(newlist, (*slice)[rightIter])
		rightIter++
		fmt.Printf("newlist: %v\n", newlist)
	}

	// Set piece of list as new list
	for i := range length {
		(*slice)[left] = newlist[i]
		fmt.Printf("slice: %v\n", (*slice))
		left++ // So we don't do (left + i) every time
	}
}
