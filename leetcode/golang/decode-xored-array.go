package main

func decode(encoded []int, first int) []int {
	res := []int{}
	res = append(res, first)

	for i := 0; i < len(encoded); i++ {
		res = append(res, res[i]^encoded[i])
	}

	return res
}

func main() {
	endcoded := []int{1, 2, 3}
	first := 1

	decode(endcoded, first)
}
