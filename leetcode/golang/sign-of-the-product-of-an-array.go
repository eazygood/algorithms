package main

import "fmt"

func arraySign(nums []int) int {
	res := 1
	for _, val := range nums {
		if val == 0 {
			return 0
		} else if val <= -1 {
			res *= -1
		}
	}

	return res

	fmt.Print(res)

	res := 1
	for _, val := range nums {
		if val <= -1 {
			res = -res
		} else if val == 0 {
			return 0
		}
	}

	return res

	return 1
}

func main() {
	nums := []int{9, 72, 34, 29, -49, -22, -77, -17, -66, -75, -44, -30, -24}
	arraySign(nums)
}
