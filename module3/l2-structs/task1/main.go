package main

import "fmt"

type Product struct {
	ID       int
	Name     string
	Price    int
	Quantity int
}

func totalValue(p Product) int {
	return p.Quantity * p.Price
}

func changeQuantity(p *Product, delta int) bool {
	if p == nil {
		return false
	}
	if p.Quantity+delta < 0 {
		return false
	}
	p.Quantity += delta
	return true
}

func main() {
	apple := Product{ID: 1, Name: "apple", Price: 100, Quantity: 5}
	fmt.Println(totalValue(apple))
	fmt.Println(changeQuantity(&apple, 3), apple.Quantity)
	fmt.Println(changeQuantity(&apple, -9), apple.Quantity)
	fmt.Println(changeQuantity(&apple, -8), apple.Quantity)
	fmt.Println(changeQuantity(&apple, 0), apple.Quantity)
	var p *Product
	fmt.Println(changeQuantity(p, 10))
}
