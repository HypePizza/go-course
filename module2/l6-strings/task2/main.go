package main

import (
	"fmt"
	"unicode/utf8"
)

func limit(str string, lim int) (res string) {
	for b, r := range str {
		if b+utf8.RuneLen(r) <= lim {
			res += string(r)
		} else {
			return res
		}
	}
	return res
}

func main() {
	str := "AЯ🙂"
	fmt.Println(limit(str, 0))
	fmt.Println(limit(str, 2))
	fmt.Println(limit(str, 3))
	fmt.Println(limit(str, 6))
	fmt.Println(limit(str, 7))
	str = "ЯA"
	fmt.Println(limit(str, 1))
	str = "ID"
	fmt.Println(limit(str, 20))
	str = ""
	fmt.Println(limit(str, 5))
}
