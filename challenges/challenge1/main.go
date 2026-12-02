// function to return unique integers from a slice
package main

import (
	"fmt"
	"slices"
)

func topUnique(nums []int, n int) []int {
	newSlice := []int{}
	if n <= 0 {
		return []int{}
	}

	for _, num := range nums {
		checks := slices.Contains(newSlice, num)
		if !checks {
			newSlice = append(newSlice, num)
			if len(newSlice )== n {
				break
			}
		}

	}

	return newSlice
}

func main() {
	fmt.Println(topUnique([]int{4, 2, 4, 7, 2, 9, 7}, 3))
	fmt.Println(topUnique([]int{1, 1, 1}, 5))
	fmt.Println(topUnique([]int{5, 6, 7}, 0))
}
