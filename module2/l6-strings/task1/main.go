package main

import (
	"fmt"
	"unicode/utf8"
)

func journalStr(str string) (b int, r int, shift []int) {
	if len(str) == 0 {
		return 0, 0, []int{}
	}
	b = len(str)
	r = utf8.RuneCountInString(str)
	for s := range str {
		shift = append(shift, s)
	}
	return
}

func main() {
	str := "ID"
	fmt.Println(journalStr(str))
	str = "ЯA🙂Б"
	fmt.Println(journalStr(str))
	str = "水A"
	fmt.Println(journalStr(str))
}
