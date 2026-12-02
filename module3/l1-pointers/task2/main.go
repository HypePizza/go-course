package main

import "fmt"

func addTo(dst *int, delta int) bool {
	if dst != nil {
		*dst += delta
		return true
	}
	return false
}

func main() {
	dst := 10
	delta := 5
	flag := addTo(&dst, delta)
	fmt.Println(dst, flag)
	delta = -3
	flag = addTo(&dst, delta)
	fmt.Println(dst, flag)
	delta = 0
	flag = addTo(&dst, delta)
	fmt.Println(dst, flag)
	var p *int
	flag = addTo(p, delta)
	fmt.Println(flag)
}
