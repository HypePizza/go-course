package main

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

func summarizeMarks(marks []string, lim int) ([]string, map[string]int) {
	resMarks := make([]string, 0)
	table := make(map[string]int)

	for _, str := range marks {
		var sBuilder strings.Builder
		for b, r := range str {
			if b+utf8.RuneLen(r) <= lim {
				sBuilder.WriteString(string(r))
			} else {
				break
			}
		}
		res := sBuilder.String()
		if len(res) == 0 {
			continue
		}
		if table[res] == 0 {
			resMarks = append(resMarks, res)
		}
		table[res] += 1

	}
	return resMarks, table
}

func checkRes(input []string, lim int, marks []string, table map[string]int) {
	fmt.Println("Входные метки:", input)
	fmt.Println("Лимит:", lim)
	fmt.Println("Выходные метки:", marks)
	for _, str := range marks {
		fmt.Printf("%s:%d,", str, table[str])
	}
	fmt.Println()
}

func main() {
	input := []string{"水A", "Я🙂", "水Б", "Я", "🙂", "A"}
	output, _ := summarizeMarks(input, 3)
	output[0] = "X"
	marks, table := summarizeMarks(input, 3)
	checkRes(input, 3, marks, table)
	fmt.Println(input, output)
	input = []string{"A", "🙂", "A", "🙂"}
	marks, table = summarizeMarks(input, 4)
	checkRes(input, 4, marks, table)
	input = []string{"A", "Я"}
	marks, table = summarizeMarks(input, 0)
	checkRes(input, 0, marks, table)
	input = []string{}
	marks, table = summarizeMarks(input, 5)
	checkRes(input, 5, marks, table)

}
