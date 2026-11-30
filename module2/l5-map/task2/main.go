package main

import "fmt"

func freqId(input []int) (map[int]int, []int) {
	var resSlice []int
	resTable := make(map[int]int)

	for _, v := range input {
		if _, ok := resTable[v]; !ok {
			resSlice = append(resSlice, v)
		}
		resTable[v] += 1
	}
	return resTable, resSlice
}

func main() {
	inputeSlice := []int{20, 12, 20, 1, 12, 20}
	resTable, resSlice := freqId(inputeSlice)
	for _, v := range resSlice {
		fmt.Printf("ID:%d, times:%d\n", v, resTable[v])
	}

}
