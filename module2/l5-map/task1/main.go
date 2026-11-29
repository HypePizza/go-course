package main

import "fmt"

func lastData(table map[int]int, id int) (val int, ok bool) {
	val, ok = table[id]
	return val, ok
}

func main() {
	table := make(map[int]int)
	table[20] = 37
	table[12] = 0
	fmt.Println("Длина таблицы:", len(table))
	fmt.Println(lastData(table, 20))
	fmt.Println(lastData(table, 12))
	table[20] = 41
	fmt.Println(lastData(table, 13))
	fmt.Println(lastData(table, 20))
	fmt.Println("Длина таблицы:", len(table))
	delete(table, 12)
	fmt.Println(lastData(table, 12))
	fmt.Println("Длина таблицы:", len(table))
	delete(table, 12)
	fmt.Println(lastData(table, 12))
	fmt.Println("Длина таблицы:", len(table))
}
