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

func showRes(resTable map[int]int, resSlice []int) {
	for _, v := range resSlice {
		fmt.Printf("ID:%d, times:%d\n", v, resTable[v])
	}
}

func main() {
	inputeSlice := []int{20, 12, 20, 1, 12, 20}
	resTable, resSlice := freqId(inputeSlice)
	fmt.Println("Первый прогон")
	showRes(resTable, resSlice)

	inputeSlice = []int{7, 7, 7}
	resTable, resSlice = freqId(inputeSlice)
	fmt.Println("Второй прогон")
	showRes(resTable, resSlice)

	inputeSlice = []int{}
	resTable, resSlice = freqId(inputeSlice)
	fmt.Println("Третий прогон")
	showRes(resTable, resSlice)
}
