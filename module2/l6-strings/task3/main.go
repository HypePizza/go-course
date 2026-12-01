package main

import (
	"fmt"
	"strconv"
	"strings"
)

func strMarks(n int, funcs ...func(int) string) string {
	var b strings.Builder
	b.Grow(len(funcs))
	for _, rule := range funcs {
		b.WriteString(rule(n))
	}
	res := b.String()
	if len(res) == 0 {
		return strconv.Itoa(n)
	}
	return res
}

func ruleMultiplicity(m int, s string) func(int) string {
	return func(value int) string {
		if value%m == 0 {
			return s
		}
		return ""
	}
}

func main() {
	multiplicity3 := ruleMultiplicity(3, "Три")
	multiplicity5 := ruleMultiplicity(5, "水")
	multiplicity2 := ruleMultiplicity(2, "🙂")
	fmt.Println("Первые два правила")
	fmt.Println(strMarks(1, multiplicity3, multiplicity5))
	fmt.Println(strMarks(2, multiplicity3, multiplicity5))
	fmt.Println(strMarks(5, multiplicity3, multiplicity5))
	fmt.Println(strMarks(15, multiplicity3, multiplicity5))
	fmt.Println(strMarks(30, multiplicity3, multiplicity5))
	fmt.Println("Все три правила")
	fmt.Println(strMarks(1, multiplicity3, multiplicity5, multiplicity2))
	fmt.Println(strMarks(2, multiplicity3, multiplicity5, multiplicity2))
	fmt.Println(strMarks(5, multiplicity3, multiplicity5, multiplicity2))
	fmt.Println(strMarks(15, multiplicity3, multiplicity5, multiplicity2))
	fmt.Println(strMarks(30, multiplicity3, multiplicity5, multiplicity2))
}
