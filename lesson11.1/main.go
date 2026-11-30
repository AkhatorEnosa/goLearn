// Lesson 11.1 — Using Concurrency (Goroutines & Channels) when the result counts is unknown by ranging over channels

package main

import (
	"fmt"
	"sync"
	"time"
)

func checkService(name string, delayMs int, ch chan string, wg *sync.WaitGroup) {
	defer wg.Done()
	
	delay := time.Duration(delayMs) * time.Millisecond
	time.Sleep(delay)
	ch <- fmt.Sprintf("[OK] %s responded in %dms", name, delayMs)
}

func main() {
	var wg sync.WaitGroup
	results := make(chan string)
	items := map[string]int{
		"Auth": 200,
		"Database": 100,
		"Billings": 150,
	}
	

	for key, item := range items {
		wg.Add(1)
		go checkService(key, item, results, &wg)
	}

	go func() {
		wg.Wait()
		close(results)
	}()


	for result := range results { 
		fmt.Println(result) 
	}

	fmt.Println("All service checks complete.")
}