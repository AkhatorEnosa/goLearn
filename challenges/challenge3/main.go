// Challenge 3: Structs & Methods — Inventory Item

package main

import "fmt"

type Product struct {
	Name string
	Price float64
	Stock int
}

func (p *Product) Sell(qty int) bool {

	if qty > 0 && qty <= p.Stock {
		p.Stock -= qty
		return true
	} else {
		return false
	}
}

func (p Product) TotalValue() float64 {
	return p.Price * float64(p.Stock)
}

func main() {
	p := Product{
		Name: "Keyboard", 
		Price: 45.00, 
		Stock: 10,
		}
	fmt.Println(p.TotalValue())
	fmt.Println(p.Sell(3))
	fmt.Println(p.Sell(20))
	fmt.Println(p.TotalValue())
}
