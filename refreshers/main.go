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

// package main

// import (
// 	"fmt"
// )

// type Book struct {
// 	Title string
// 	Pages int
// 	ReadPages int
// }

// func (b *Book) Read(pages int) error {

// 	if pages <= 0 || b.ReadPages + pages > b.Pages {
// 		return fmt.Errorf("invalid number of pages to read")
// 	}

// 	b.ReadPages += pages
// 	return nil
// }

// func (b Book) ProgressPercent() float64 {
// 	if b.Pages <=0 {
// 		return 0
// 	}
// 	return float64(b.ReadPages) / float64(b.Pages) * 100
// }

// func main() {
// 	book := Book{Title: "Go Programming", Pages: 300, ReadPages: 200}

// 	err := book.Read(200)
// 	if err != nil {
// 		fmt.Println("Error reading book:", err)
// 	} else {
// 		fmt.Printf("Read %d pages. Progress: %.2f%%\n", book.ReadPages, book.ProgressPercent())
// 	}
// }

// type Counter struct{ n int }
// func addWrong(c Counter) { c.n++ }
// func addRight(c *Counter) { c.n++ }

// func main() {
// 	c := Counter{n: 1}
// 	addWrong(c)
// 	addRight(&c)
// 	fmt.Println(c.n)
// }

//implicit interfaces

// package main

// import "fmt"

// type Notifier interface {
// 	Notify(recipient, message string) error
// }

// type EmailSender struct {
// 	From string
// }

// func (e EmailSender) Notify(recipient, message string) error {
// 	fmt.Printf("Sending email from %s to %s: %s\n", e.From, recipient, message)

// 	return nil
// }

// type SMSSender struct {
// 	SenderID string
// }

// func (s SMSSender) Notify(recipient, message string) error {
// 	fmt.Printf("Sending SMS from %s to %s: %s\n", s.SenderID, recipient, message)

// 	return nil
// }

// func SendAlert(n Notifier, to, msg string) {
// 	n.Notify(to, msg)
// }

// func main() {
// 	email := EmailSender{From: "alerts@relayhook.dev"}
// 	sms := SMSSender{SenderID: "RelayHook"}

// 	SendAlert(email, "ops@example.com", "Queue backlog high")
// 	SendAlert(sms, "+2348000000000", "Queue backlog high")
// }

// struct embedding(COMPOSITION) is a way to include one struct type within another struct type in Go. This allows the outer struct to inherit the fields and methods of the embedded struct, enabling code reuse and composition.

// package main

// import "fmt"

// type AuditMeta struct {
// 	CreatedBy string
// }

// func (a AuditMeta) Author() string {
// 	return a.CreatedBy
// }

// type Job struct {
// 	AuditMeta
// 	ID string
// }

// func main() {
// 	j := Job{
// 		AuditMeta: AuditMeta{
// 			CreatedBy: "Osa",
// 		},
// 		ID: "1234",
// 	}

// 	fmt.Println(j.ID, "by", j.Author())
// }

// mini challenge on interface

// package main

// import (
// 	"errors"
// 	"fmt"
// )

// // implicit interface implementation
// type PaymentProcessor interface{
// 	Charge(amount int) error
// }

// // CardProcessor struct
// type CardProcessor struct {
// 	Recipient string
// 	Balance int
// }

// // Charge method implements the PaymentProcessor interface for CardProcessor
// func (c *CardProcessor) Charge(amount int) error {
// 	if amount <= 0 {
// 		return errors.New("amount must be greater than zero")
// 	}  else if amount  > c.Balance {
// 		return errors.New("insufficient funds")
// 	} else {

// 		c.Balance -= amount
// 		fmt.Printf("You transfered %d to %s. You new Balance is %d\n", amount, c.Recipient, c.Balance)

// 		return nil
// 	}
// }

// // BankTransferProcessor struct embeds CardProcessor
// type BankTransferProcessor struct {
// 	CardProcessor
// }

// // Charge method implements the PaymentProcessor interface for BankTransferProcessor
// func (b BankTransferProcessor) Charge(amount int) error {
// 	if amount <= 0 {
// 		return errors.New("amount must be greater than zero")
// 	}  else if amount  > b.Balance {
// 		return errors.New("insufficient funds")
// 	} else {

// 		b.Balance -= amount
// 		fmt.Printf("You transfered %d to %s. You new Balance is %d\n", amount, b.Recipient, b.Balance)

// 		return nil
// 	}
// }

// // RunPayment function takes a PaymentProcessor interface and an amount, and calls the Charge method on the processor
// func RunPayment(p PaymentProcessor, amount int) error {
// 	if amount <= 0 {
// 		return errors.New("amount must be greater than zero")
// 	}

// 	return p.Charge(amount)
// }

// func main() {
// 	// Create instances of CardProcessor and BankTransferProcessor
// 	card := &CardProcessor{
// 		Recipient: "Nohn",
// 		Balance: 5000,
// 	}
// 	bank := BankTransferProcessor{
// 		CardProcessor : CardProcessor{
// 			Recipient: "Nohn",
// 			Balance: 5000,
// 		},
// 	}

// 	// Run payments using the RunPayment function
// 	err := RunPayment(card, 50000)
// 	if err != nil {
// 		fmt.Println("Error:", err)
// 	}

// 	err2 := RunPayment(bank, 500)
// 	if err2 != nil {
// 		fmt.Println("Error:", err2)
// 	}
// }

// package main

// import (
// 	"encoding/json"
// 	"fmt"
// )

// type Expense struct {
// 	ID int `json:"id"`
// 	Category string `json:"category"`
// 	Amount int `json:"amount"`
// 	Note string `json:"note"`
// }

// func main() {
// 	item := Expense{
// 		ID: 1,
// 		Category: "Food",
// 		Amount: 1000,
// 		Note: "Lunch",
// 	}

// 	rawJSON,  err := json.MarshalIndent(item, "", "  ")

// 	if err != nil {
// 		panic(err)
// 	}

// 	fmt.Printf("Encoded %s, %T\n", string(rawJSON), rawJSON)

// 	var decodedItem Expense
// 	if err := json.Unmarshal(rawJSON, &decodedItem); err != nil {
// 		panic(err)
// 	}

// 	fmt.Printf("Decoded Item: %+v\n", decodedItem)
// 	fmt.Println(item)
// }

// package main

// import (
// 	"errors"
// 	"fmt"
// 	"os"
// )

// func loadOrInit(path string) ([]byte, error) {
// 	data, err := os.ReadFile(path)

// 	if err != nil {
// 		if errors.Is(err, os.ErrNotExist) {
// 			return []byte{}, nil
// 		}
// 		return nil, fmt.Errorf("read file %s: %w", path, err)
// 	}

// 	return data, nil
// }

// func main() {
// 	path := "expenses.json"

// 	data, err := loadOrInit(path)

// 	if err != nil {
// 		fmt.Println("Error loading file:", err)
// 	}

// 	if len(data) == 0 {
// 		fmt.Println("File does not exist or is empty.")
// 	} else {
// 		fmt.Println("Data loaded:", string(data))
// 	}

// 	if err := os.WriteFile(path, data, 0600); err != nil {
// 		fmt.Println("Error writing file:", err)
// 		return
// 	}
// 	fmt.Println("Data written to file:", path)
// }

// package main

// import (
// 	"flag"
// 	"fmt"
// 	"os"
// )

// func main() {
// 	if len(os.Args) < 2 {
// 		fmt.Println("usage: tracker <add|list> [flags]")

//  		// add how to use the program with commands and flags for example "add -category=food -amount=1500" adds category of food and amount of 1500
// 		fmt.Println("Commands:")
// 		fmt.Println("  add -category=food -amount=1500  adds category of food and amount of 1500 ")
// 		fmt.Println(" list List all expenses")

// 		return

// 	}

// 	switch os.Args[1] {
// 		case "add":
// 			addCmd := flag.NewFlagSet("add", flag.ExitOnError)
// 			category := addCmd.String("category", "general", "expensse category")
// 			amount := addCmd.Int("amount", 0, "amount in minor units")
// 			_ = addCmd.Parse(os.Args[2:])

// 			fmt.Printf("Adding expense: category=%s, amount=%d\n", *category, *amount)
// 		case "list":
// 			listCmd := flag.NewFlagSet("list", flag.ExitOnError)
// 			_ = listCmd.Parse(os.Args[2:])

// 			fmt.Printf("Listing expenses...\n")
// 		default:
// 			fmt.Println("Unknown command:", os.Args[1])
// 	}
// }

// Interfaces practice
// package main

// import (
// 	"fmt"
// 	"math"
// )

// type Shape interface {
// 	Area() float64
// 	Perimeter() float64
// }

// type Circle struct {
// 	radius float64
// }

// type Square struct {
// 	side float64
// }

// func (c Circle) Area() float64 {
// 	return math.Pi * c.radius * c.radius
// }

// func (c Circle)  Perimeter() float64 {
// 	return 2 * math.Pi * c.radius
// }

// func (s Square) Area() float64 {
// 	return s.side * s.side
// }

// func (s Square) Perimeter() float64 {
// 	return 4 * s.side
// }

// // IMplement stringer to
// func (c Circle) String() string {
// 	return "Circle"
// }

// func (s Square) String() string {
// 	return "Square"
// }

// func printAreaAndPerimeter(p Shape) {
// 	fmt.Printf("Area for %v: %.2f\n", p, p.Area())
// 	fmt.Printf("Perimeter %v: %.2f\n", p, p.Perimeter())
// }

// func main() {
// 	c := Circle{radius: 3}
// 	sq := Square{side: 3}

// 	printAreaAndPerimeter(c)
// 	printAreaAndPerimeter(sq)
// }

// goroutines

// package main

// import (
// 	"fmt"
// 	"time"
// )

// func fetchEndpoint(name string, delay time.Duration) {
// 	time.Sleep(delay)
// 	fmt.Println("finished", name)
// }

// func main() {
// 	go fetchEndpoint("payments-api", 80*time.Millisecond)
// 	go fetchEndpoint("orders-api", 40*time.Millisecond)

// 	time.Sleep(1500 * time.Millisecond)
// }

// Channels(buffered)
// package main

// import "fmt"

// func main() {
// 	jobs := make(chan string)
// 	jobs <- "event_1"
// 	jobs <- "event_2"
// 	jobs <- "event_3?"
// 	close(jobs)

// 	for {
// 		job, ok := <- jobs

// 		if !ok {
// 			fmt.Println("channel close and drained")
// 			break
// 		}
// 		fmt.Println("processing", job)
// 	}
// }

// select
// package main

// import (
// 	"fmt"
// 	"time"
// )

// func main() {
// 	resultChan := make(chan string, 1)

// 	go func() {
// 		time.Sleep(120 * time.Millisecond)
// 		resultChan <- "webhook delivered (200 OK)"
// 	}()

// 	select {
// 		case res := <-resultChan:
// 			fmt.Println("Success:", res)
// 		case <- time.After(150 * time.Millisecond):
// 			fmt.Println("Time out before response arrived")
// 	}
// }

// channels mini challenge
// package main

// import (
// 	"fmt"
// 	// "time"
// )

// func sendToChannel(ch chan string) {
// 	// time.Sleep(100 * time.Millisecond)
// 	ch <- "job done"
// 	ch <- "job done 2"
// 	close(ch)
// }

// func main() {
// 	ch := make(chan string)

// 	go sendToChannel(ch)

// 	for {
// 		_ch, ok := <-ch
// 		if !ok {
// 			fmt.Print("channel closed and drained")
// 			break
// 		}
// 		fmt.Println("processing: ", _ch)
// 	}
// }

// select {
// 	case res := <-ch:
// 		fmt.Println(res)
// 	case <- time.After(150 * time.Millisecond):
// 		fmt.Println("job timed out")
// }

// sync.WaitGroup
// package main

// import (
// 	"fmt"
// 	"sync"
// )

// func checkService(name string, wg *sync.WaitGroup) {
// 	defer wg.Done()

// 	fmt.Println("checked:", name)
// }

// func main() {
// 	var wg sync.WaitGroup
// 	services := []string{"payments", "auth", "ledger"}

// 	for _, svc := range services {
// 		wg.Add(1)
// 		go checkService(svc, &wg)
// 	}

// 	wg.Wait()
// 	fmt.Println("all checks complete")
// }

// sync.Mmutex

//package main

// import (
// 	"fmt"
// 	"sync"
// )

// type SafeCounter struct {
// 	mu    sync.Mutex
// 	count int
// }

// func (c *SafeCounter) Inc() {
// 	c.mu.Lock()
// 	defer c.mu.Unlock() // guaranteed unlock even if something returns early
// 	c.count++
// }

// func (c *SafeCounter) Value() int {
// 	c.mu.Lock()
// 	defer c.mu.Unlock()
// 	return c.count
// }

// func main() {
// 	var wg sync.WaitGroup
// 	counter := &SafeCounter{}

// 	for i := 0; i < 100; i++ {
// 		wg.Add(1)
// 		go func() {
// 			defer wg.Done()
// 			counter.Inc()
// 		}()
// 	}

// 	wg.Wait()
// 	fmt.Println("final count:", counter.Value()) 
// }

// context.Context
// package main

// import (
// 	"context"
// 	"fmt"
// 	"time"
// )

// func runTask(ctx context.Context) error {
// 	select {
// 		case <-time.After(300 * time.Millisecond):
// 			return nil
// 		case <-ctx.Done():
// 			return fmt.Errorf("task aborted: %w", ctx.Err())
// 	}
// }

// func main() {
// 	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)

// 	defer cancel()

// 	if err := runTask(ctx); err != nil {
// 		fmt.Println("result:", err)
// 	}
// }

package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func worker(ctx context.Context, wg *sync.WaitGroup, errCh chan<- error) {
	defer wg.Done()
	select {
	case <-time.After(250 * time.Millisecond):
		errCh <- nil
	case <-ctx.Done():
		err := fmt.Errorf("task aborted: %w", ctx.Err())
		errCh <- err
	}
}

func main() {
	var wg sync.WaitGroup
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Millisecond)
	defer cancel()

	errCh := make(chan error, 1)
	wg.Add(1)

	go worker(ctx, &wg, errCh)

	wg.Wait()
	close(errCh)

	if err := <-errCh; err != nil {
		fmt.Println("result:", err)
	}
}