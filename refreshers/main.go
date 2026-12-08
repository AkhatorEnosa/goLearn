// package main

// import "fmt"

// func main() {
// 	var serviceName string = "Service"
// 	const port int = 8080
// 	rateLimit := 120
// 	connected := false

// 	fmt.Printf("Service Name: %s, Port: %d, Rate Limit: %d, Connected: %t\n", serviceName, port, rateLimit, connected)
// }

// package main

// import "fmt"

// func main() {
// 	statusCode := 200

// 	switch {
// 		case statusCode >= 200 && statusCode < 204:
// 			fmt.Println("OK")
// 		case statusCode >= 400 && statusCode < 500:
// 			fmt.Println("Client Error")
// 		case statusCode > 500:
// 			fmt.Println("Server Error")
// 		default:
// 			fmt.Println("Other")
// 	}
// }

// package main

// import (
// 	"errors"
// 	"fmt"
// )

// func withdraw(balance, amount int) (int, error) {
// 	if amount <= 0 {
// 		return 0, errors.New("amount must be greater than zero")
// 	}  else if amount > balance {
// 		return 0, errors.New("insufficient funds")
// 	} else {
// 		return balance -amount, nil
// 	}
// }


// func main() {
// 	result, err := withdraw(1000, -200)

// 	if err != nil {
// 		fmt.Println("Error:", err)
// 		return
// 	}

// 	fmt.Println("New balance:", result)
// }

// package main

// import "fmt"

// func sumPositive(numbers []int) int {
// 	total := 0
// 	for _, num := range numbers {
// 		if num > 0 {
// 			total += num
// 		}
// 	}

// 	return total
// }

// func main() {
// 	fmt.Println(sumPositive([]int{1, -2, 3, 4, -5}))

	// prices := []int{1500, 3000, 4500}
	// total := 0

	// // If you don't need the index, replace it with _ (blank identifier).
	// for _, price := range prices {
	// 	price += 100
	// 	total += price
	// }

	// // If you only need the index, omit the second variable: for i := range prices { ... }
	// for i := range prices {
	// 	prices[i] += 100
	// }

	// fmt.Println("Total:", total, "Updated Prices:", prices)

	// nums := []int{10, 20, 30, 40, 50}
	// window := nums[1:3] // elements at index 1 and 2 -> [20, 30]

	// window[0] = 999 // mutates nums[1] too because they share the backing array!
	// nums[1] = 888 // mutates nums[0] too because they share the backing array!
	// fmt.Println("nums:", nums)

	// nums := []int{2, 4, 6, 8}
	// sub := nums[1:3]
	// sub[1] = 60
	// fmt.Println(nums[2], len(sub))
// }

// package main

// import "fmt"

// func main() {
// 	object := make(map[string]int)

// 	fmt.Println("Initial map:", object)
// }

// func main() {
// 	// Safe empty map with make
// 	counts := make(map[string]int)
// 	counts["webhook.sent"] = 12
// 	counts["webhook.failed"]++ // missing key defaults to 0, so ++ sets it to 1

// 	// Map literal
// 	statusLabels := map[int]string{
// 		200: "OK",
// 		404: "Not Found",
// 	}

// 	// Reading a missing key returns zero value ("")
// 	fmt.Println("missing:", statusLabels[500])

// 	// Comma-ok idiom: distinguish missing key from existing zero value
// 	val, exists := statusLabels[404]
// 	if exists {
// 		fmt.Println("found:", val)
// 	}

// 	// Deleting a key (safe even if key does not exist)
// 	delete(counts, "webhook.failed")

// 	// Iterating over a map — order is intentionally randomized by Go!
// 	for k, v := range counts {
// 		fmt.Println(k, "->", v)
// 	}
// }

// package main

// import (
// 	"fmt"
// 	// "strings"
// )

// func countWords(words []string) map[string]int {
// 	counts := map[string]int{}

// 	for _, word := range words {
// 		counts[word]++
// 	}

// 	return counts
// }

// func main() {
// 	fmt.Println(countWords([]string{"apple", "banana", "apple", "orange", "banana", "apple"}))
// 	// msg := "Go backend"

// 	// // len(msg) counts bytes, not necessarily Unicode characters
// 	// fmt.Println("byte len:", len(msg))
// 	// fmt.Println("has prefix:", strings.HasPrefix(msg, "Go"))
// 	// fmt.Println("upper:", strings.ToUpper(msg))

// 	// // range over a string yields byte index and rune (Unicode code point)
// 	// for idx, r := range "₦500" {
// 	// 	fmt.Printf("byte %d: rune %c\n", idx, r)
// 	// }
// 	var m map[string]int;

// 	fmt.Println(m)
// }


package main

import (
	"fmt"
)

type Service struct {
	Name string
	Port int
	Up bool
}

func main() {
	s1 := Service{
		Name: "AuthService",
		Port: 8080,
		Up: true,
	}

	var s2 Service

	fmt.Println("Service 1:", s1)
	fmt.Println("Service 2:", s2)
}