package main

import "fmt"

func selection(input []int, rule func(int) bool) []int {
	if len(input) == 0 {
		return []int{}
	}
	res := make([]int, 0)
	for _, v := range input {
		if rule(v) {
			res = append(res, v)
		}
	}
	return res

}
func ruleBorder(lo int, hi int) func(int) bool {
	return func(value int) bool {
		return value >= lo && value <= hi
	}
}
func ruleMore(lo int) func(int) bool {
	return func(value int) bool {
		return value > lo
	}
}

func ruleLess(hi int) func(int) bool {
	return func(value int) bool {
		return value < hi
	}
}
func ruleAll() func(int) bool {
	return func(value int) bool {
		return true
	}
}

func main() {
	input := []int{-2, 0, 5, 5, 8}
	rule1 := ruleBorder(0, 5)
	rule2 := ruleLess(0)
	rule3 := ruleMore(8)
	rule4 := ruleAll()
	//res := make([]int, len(selection(input, rule1)))
	res := selection(input, rule1)
	fmt.Println(res)
	res[0] = 100
	fmt.Println(input)
	fmt.Println(res)
	fmt.Println(selection(input, rule2))
	fmt.Println(selection(input, rule3))
	fmt.Println(selection([]int{}, rule1))
	fmt.Println(selection([]int{4, 4}, rule4))

}
