// Lesson 11 — Concurrency (Goroutines & Channels)

package main

import (
	"fmt"
	// "sync"
	"time"
)

// func say(msg int, wg *sync.WaitGroup) {
// 	defer wg.Done()
// 	fmt.Printf("Worker %d starting...\n", msg)
// 	time.Sleep(150 * time.Millisecond)
// 	fmt.Printf("Worker %d done.\n", msg)
// }

// func main() {
// 	var wg sync.WaitGroup

// 	for i := 1; i <= 3; i++ {
// 		wg.Add(1)
// 		go say(i, &wg)
// 	}

// 	wg.Wait()
// 	fmt.Println("All done.")
// }

// func fetchPrice(item string, ch chan string) {
// 	time.Sleep(100 * time.Millisecond)

// 	ch <- fmt.Sprintf("%s: $4.50", item)
// }

// func main() {
// 	ch := make(chan string)

// 	go fetchPrice("Coffee", ch)
// 	go fetchPrice("Bagel", ch)

// 	r1 := <-ch
// 	r2 := <-ch

// 	fmt.Println(r1)
// 	fmt.Println(r2)
// }

func checkService(name string, delayMs int, ch chan string) {
	delay := time.Duration(delayMs) * time.Millisecond
	time.Sleep(delay)
	ch <- fmt.Sprintf("[OK] %s responded in %dms", name, delayMs)
}

func main() {
	results := make(chan string)
	
	go checkService("Auth", 200, results)
	go checkService("Database", 100, results)
	go checkService("Billing", 500, results)

	for i := 0; i < 3; i++ { 
		fmt.Println(<-results) 
	}

	fmt.Println("All service checks complete.")
}