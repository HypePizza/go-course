package main

import (
	"fmt"
)

func removeAt(nums *[]int, index int) bool {
	if nums == nil {
		return false
	}
	if index < 0 || index >= len(*nums) {
		return false
	}

	*nums = append((*nums)[:index], (*nums)[index+1:]...)
	return true
}

func main() {
	input := []int{10, 20, 30, 40}
	index := 1
	flag := removeAt(&input, index)
	fmt.Println(input, flag)
	input = []int{10, 20}
	index = 0
	flag = removeAt(&input, index)
	fmt.Println(input, flag)
	input = []int{10}
	index = 0
	flag = removeAt(&input, index)
	fmt.Println(input, flag)
	input = []int{10, 20}
	index = 2
	flag = removeAt(&input, index)
	fmt.Println(input, flag)
	input = []int{10, 20}
	index = -1
	flag = removeAt(&input, index)
	fmt.Println(input, flag)
	input = []int{}
	index = 0
	flag = removeAt(&input, index)
	fmt.Println(input, flag)
	input = []int{10, 20}
	index = 1
	flag = removeAt(&input, index)
	fmt.Println(input, flag)
	var p []int
	flag = removeAt(&p, 1)
	fmt.Println(flag)
	var c *[]int
	flag = removeAt(c, 1)
	fmt.Println(flag)

}
