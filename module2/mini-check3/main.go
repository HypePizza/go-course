package main

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

func aboba(marks []string, lim int) ([]string, map[string]int) {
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
		resMarks = append(resMarks, res)
		table[res] += 1
	}
	return resMarks, table
}

func main() {
	input := []string{"水A", "Я🙂", "水Б", "Я", "🙂", "A"}
	output, _ := aboba(input, 3)
	output[0] = "X"
	fmt.Println(aboba(input, 3))
	fmt.Println(input, output)
	input = []string{"A", "🙂", "A", "🙂"}
	fmt.Println(aboba(input, 4))
	input = []string{"A", "Я"}
	fmt.Println(aboba(input, 0))
	input = []string{}
	fmt.Println(aboba(input, 5))

}
