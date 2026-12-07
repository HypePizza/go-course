package main

func sumLocal(a, b int) int {
	sum := a + b
	return sum
}

func sumPointer(a, b int) *int {
	sum := a + b
	return &sum
}

func increment(p *int) {
	*p++
}

func main() {
	sum := sumLocal(1, 1)
	//fmt.Println(sum)
	println(sum)
	//fmt.Println(*sumPointer(1, 1))
	println(*sumPointer(1, 1))
	p := 0
	increment(&p)
	//fmt.Println(p)
	println(p)

}
