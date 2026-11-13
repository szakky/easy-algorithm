package main

import (
	"fmt"

	"github.com/szakky/easy-algorithm/search"
)

func main() {
	numbers := []int{10, 20, 30, 40, 50, 60, 70, 80, 90}
	index, found := search.LinearSearch(numbers, 70)
	index, found = search.BinarySearch(numbers, 80)

	if found {
		fmt.Println("found at index:", index)
	} else {
		fmt.Println("not found")
	}
}
