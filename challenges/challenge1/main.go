// Challenge 1: function to return unique integers from a slice
package main

import (
	"fmt"
)

func topUnique(nums []int, n int) []int {
	newSlice := []int{}
	seen := map[int]bool{}
	if n <= 0 {
		return []int{}
	}

	for _, num := range nums {
		
		if !seen[num] {
			newSlice = append(newSlice, num)
			if len(newSlice )== n {
				break
			}
			seen[num] = true
		}

	}
	fmt.Print(seen)
	return newSlice
}

func main() {
	fmt.Println(topUnique([]int{4, 2, 4, 7, 2, 9, 7}, 3))
	fmt.Println(topUnique([]int{1, 1, 1}, 5))
	fmt.Println(topUnique([]int{5, 6, 7}, 0))
}
