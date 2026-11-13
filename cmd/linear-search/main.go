package main

import (
	"fmt"

	"github.com/szakky/easy-algorithm/search"
)

func main() {
	numbers := []int{10, 20, 30, 40, 50}
	index, found := search.LinearSearch(numbers, 40)

	if found {
		fmt.Println("found at index:", index)
	} else {
		fmt.Println("not found")
	}
}
