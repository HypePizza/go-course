package main

import "fmt"

func main() {
	args := [5]int{4, 8, 12, 16, 20}
	args1 := args

	cp := args[1:3]
	fmt.Printf("%v len:%d, cap:%d\n", cp, len(cp), cap(cp))
	fmt.Printf("%v len:%d, cap:%d\n\n", args1, len(args1), cap(args1))

	args3 := make([]int, 5)
	copy(args3, cp)
	cp[0] = 80
	fmt.Printf("%v len:%d, cap:%d\n", args3, len(args3), cap(args3))
	fmt.Printf("%v len:%d, cap:%d\n\n", args1, len(args1), cap(args1))

	cp = append(cp, 99)
	fmt.Printf("%v len:%d, cap:%d\n", args, len(args), cap(args))
	fmt.Printf("%v len:%d, cap:%d\n\n", args1, len(args1), cap(args1))

	args2 := make([]int, 5)
	copy(args2, cp)
	args2[0] = -1
	fmt.Printf("%v len:%d, cap:%d\n", args2, len(args2), cap(args2))
	fmt.Printf("%v len:%d, cap:%d\n\n", args, len(args), cap(args))

	args = [5]int{4, 8, 12, 16, 20}
	cp = args[3:5]
	cp = append(cp, 77)
	cp[0] = 100
	fmt.Printf("%v len:%d, cap:%d\n\n", args, len(args), cap(args))
	fmt.Printf("%v len:%d, cap:%d\n\n", cp, len(cp), cap(cp))
}
