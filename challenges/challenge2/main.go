// Challenge 2: Maps — Anagram / Frequency Checker

package main

import "fmt"

func sameCounts(a, b []string) bool {
    if len(a) != len(b) {
        return false
    }

    mapA := map[string]int{}
    mapB := map[string]int{}

    for _, word := range a {
        mapA[word]++
    }

    for _, word := range b {
        mapB[word]++
    }

    for word, countA := range mapA {
        countB, exists := mapB[word]

        if !exists || countA != countB {
            return false
        }
    }

    return true
}

func main() {
    fmt.Println(sameCounts([]string{"go", "sql", "go"}, []string{"sql", "go", "go"}))
}