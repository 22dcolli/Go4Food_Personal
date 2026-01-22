// Code from https://go.dev/doc/tutorial/getting-started

package main

import (
	"fmt"
)

func main() {
	fmt.Println("Hello, world!")
	//toSort := []uint8{29, 17, 5, 38}
	// Go is 0-indexed
	fmt.Printf("meow %d", (5 / 2))

}

// In-place merge sort
func mergeSort(slice *[]uint8, left uint8, center uint8, right uint8) {
	var length uint8 = (right - left)
	if (length) <= 1 {
		return
	} else if (length) == 2 {
		if (*slice)[0] > (*slice)[1] {
			(*slice)[1], (*slice)[0] = (*slice)[0], (*slice)[1]
		}
		return
	}

	mergeSort(slice, left, center/2, center)
	mergeSort(slice, center+1, (right+center+1)/2, right)

	var leftIter uint8 = left
	var rightIter uint8 = center + 1
	newlist := []uint8{}
	for leftIter <= center {
		if (*slice)[leftIter] < (*slice)[rightIter] {
			newlist = append(newlist, (*slice)[leftIter])
			leftIter++
		} else {
			newlist = append(newlist, (*slice)[rightIter])
			rightIter++
		}
	}
	for rightIter <= right {
		newlist = append(newlist, (*slice)[rightIter])
		rightIter++
	}
	*slice = newlist
}
