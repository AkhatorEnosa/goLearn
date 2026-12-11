package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

type Expense struct {
	ID       int     `json:"id"`
	Title    string  `json:"title"`
	Category string  `json:"category"`
	Amount   float64 `json:"amount"`
}

func loadOrInit(path string) ([]byte, error) {
	 data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []byte("[]"), nil
		}
		return nil, fmt.Errorf("read file %s: %w", path, err)
	}
	return data, nil
}

func generateTotalAmount(e []Expense) {
	var totalAmount float64
	for _, val := range e {
		totalAmount += val.Amount
	}

	fmt.Println("Total Amount: ", totalAmount)
}

func main() {
	var expenses []Expense
	path := "expenses.json"

	data, err := loadOrInit(path)
	if err != nil {
		fmt.Println("Error loading or initializing file:", err)
		return
	}

	var decoded []Expense

	if err = json.Unmarshal(data, &decoded); err != nil {
		fmt.Println("unmarshal error:", err)
		return
	}

	if len(decoded) == 0 {
		if err := os.WriteFile(path, data, 0600); err != nil {
			fmt.Println("write error:", err)
			return
		}
	}

	expenses = append(expenses, decoded...)
	var lastID int

	if len(expenses) != 0 {
		lastID = expenses[len(expenses) - 1].ID
	} else {
		lastID = 0
	}

	item := Expense{
		ID:       lastID + 1,
		Title:    "Groceries",
		Category: "Food",
		Amount:   340.75,
	}

	if len(decoded) != 0 && item == decoded[len(decoded) - 1] {
		fmt.Println("Same")
		return
	}

	expenses = append(expenses, item)

	rawJSON, err := json.MarshalIndent(expenses, "", "  ")
	if err != nil {
		fmt.Println("Error marshalling JSON:", err)
		return
	}

	if err := os.WriteFile(path, rawJSON, 0600); err != nil {
		fmt.Println("write error:", err)
		return
	}
	fmt.Println("Expense saved successfully.")

	
	generateTotalAmount(expenses)
}