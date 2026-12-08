// Challenge 5: Concurrency — Parallel Squarer with Channel

package main

import "fmt"

func squareAll(num []int) []int {
	squared := make([]int, len(num))
	ch := make(chan int)


		for _, n := range num {
			go func() {
				ch <- n * n
				close(ch)
			}()
		}

	for i := range num {
		squared[i] = <-ch
	}

	return squared
}

func main() {
	fmt.Println(squareAll([]int{-3, 0, 7}))
	fmt.Println(squareAll([]int{2, 5, 8, 10}))
	fmt.Println(squareAll([]int{}))
}

// squareAll([]int{2, 5, 8, 10}) -> []int{4, 25, 64, 100}

// squareAll([]int{-3, 0, 7}) -> []int{9, 0, 49}

// squareAll([]int{}) -> []int{}