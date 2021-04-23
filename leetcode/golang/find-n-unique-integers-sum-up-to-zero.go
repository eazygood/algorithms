package main

import (
	"math"
)

func sumZero(n int) []int {
	if n <= 1 {
		return []int{0}
	}

	res := []int{}
	if n%2 != 0 {
		res = append(res, 0)
	}

	t := float64(n)
	val := math.Floor(t / 2)

	for i := 0; i < int(val); i++ {
		res = append(res, n-i)
		res = append(res, -n+i)

	}

	return res
}

func main() {
	n := 5
	sumZero(n)
}
