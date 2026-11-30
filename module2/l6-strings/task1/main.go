package main

import (
	"fmt"
	"unicode/utf8"
)

func journalStr(str string) {
	if len(str) == 0 {
		return
	}
	fmt.Println("кол-во байт:", len(str))
	fmt.Println("кол-во рун:", utf8.RuneCountInString(str))
	for s, r := range str {
		fmt.Printf("руна:%c, смещение:%v\n", r, s)
	}
}

func main() {
	str := "ID"
	journalStr(str)
	str = "ЯA🙂Б"
	journalStr(str)
	str = "水A"
	journalStr(str)
}
