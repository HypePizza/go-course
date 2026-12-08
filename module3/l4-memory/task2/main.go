package main

func buildGrowing(n int) []int {
	if n <= 0 {
		return nil
	}
	var res []int
	for i := range n {
		res = append(res, i)
	}
	return res
}

func buildPreallocated(n int) []int {
	if n <= 0 {
		return nil
	}
	res := make([]int, 0, n)
	for i := range n {
		res = append(res, i)
	}
	return res

}

func main() {
	res1 := buildGrowing(1)
	res10 := buildGrowing(10)
	res1000 := buildGrowing(1000)
	println(len(res1), cap(res1))
	println(len(res10), cap(res10))
	println(len(res1000), cap(res1000))

	resPrel1 := buildPreallocated(1)
	resPrel10 := buildPreallocated(10)
	resPrel1000 := buildPreallocated(1000)
	println(len(resPrel1), cap(resPrel1))
	println(len(resPrel10), cap(resPrel10))
	println(len(resPrel1000), cap(resPrel1000))
}
