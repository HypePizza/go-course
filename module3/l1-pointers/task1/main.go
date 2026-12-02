package main

import "fmt"

func swap(a, b *int) {
	p := *a
	*a = *b
	*b = p
}

func main() {
	a := 10
	b := 20
	fmt.Println(a, b)
	swap(&a, &b)
	fmt.Println(a, b)

}
