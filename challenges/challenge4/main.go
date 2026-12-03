// Challenge 4: Errors — Safe Percentage Parser
package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

func parseDiscount(raw string) (float64, error) {
	parsed, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)

	if err != nil ||  parsed < 0 || parsed > 100{
		return 0, err
	} else if parsed < 0 || parsed > 100 {
		return 0, errors.New("discount must be between 0 and 100")
	}

	return parsed, nil
}

func main() {
	fmt.Println(parseDiscount("  25.5  "))
	fmt.Println(parseDiscount("0"))
	fmt.Println(parseDiscount("100"))
	fmt.Println(parseDiscount("-5"))
	fmt.Println(parseDiscount("abc"))
}


//  parseDiscount("  25.5  ") -> 25.5, nil

// parseDiscount("0") -> 0.0, nil

// parseDiscount("100") -> 100.0, nil

// parseDiscount("-5") -> 0, <error>

// parseDiscount("120") -> 0, <error>

// parseDiscount("abc") -> 0, <error>