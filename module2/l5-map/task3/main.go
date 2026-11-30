package main

import (
	"fmt"
	"maps"
)

func sensData(data map[int]int) map[int]int {
	snapData := make(map[int]int)
	snapData = maps.Clone(data)
	return snapData
}

func checkData(data map[int]int) {
	for k, v := range data {
		fmt.Printf("id:%d, value:%d\n", k, v)
	}
}
func main() {
	data := make(map[int]int)
	data[12] = 0
	data[20] = 41
	snap := sensData(data)
	data[20] = 45
	delete(data, 12)
	data[13] = 17
	checkData(snap)
	snap[20] = 99
	checkData(data)

	fmt.Println("Empty data")
	emptyData := make(map[int]int)
	snap = sensData(emptyData)
	snap[20] = 99
	fmt.Println("Длина")
	fmt.Println(len(snap), len(emptyData))
}
