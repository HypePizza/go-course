package main

import (
	"fmt"
	"strconv"
)

func meter(str string, count func(int) int, markEnd func() int) error {
	defer markEnd()
	value, err := strconv.Atoi(str)
	if err != nil {
		return fmt.Errorf("ошибка: %v", err)
	}
	count(value)
	return nil

}

func showRes(sum int, counterEnd int, counterErr int) {
	fmt.Printf("сумма:%d\t", sum)
	fmt.Printf("завершено попыток:%d\t", counterEnd)
	fmt.Printf("получено ошибок:%d\n", counterErr)

}

func main() {
	sum := 0
	end := 0
	counterErr := 0
	counterSum := func(value int) int {
		sum += value
		return sum + value
	}
	counterEnd := func() int {
		end += 1
		return end
	}
	err := meter("5", counterSum, counterEnd)
	if err != nil {
		counterErr++
	}
	showRes(sum, end, counterErr)
	err = meter("abc", counterSum, counterEnd)
	if err != nil {
		counterErr++
	}
	showRes(sum, end, counterErr)
	err = meter("-2", counterSum, counterEnd)
	if err != nil {
		counterErr++
	}
	showRes(sum, end, counterErr)
}
