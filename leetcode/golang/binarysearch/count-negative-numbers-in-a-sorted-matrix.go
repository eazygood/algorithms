package main

import "fmt"

func countNegatives(grid [][]int) int {
	res := 0

	for _, outer := range grid {
		res += BinarySearch(outer)
	}

	fmt.Print(res)

	return res
}

func BinarySearch(haystack []int) int {
	i := len(haystack)
	low := 0
	high := len(haystack) - 1

	for low <= high {
		median := (low + high) / 2

		if haystack[median] >= 0 {
			low = median + 1
		} else if haystack[median] < 0 {
			high = median - 1
			i = median
		}
	}

	return len(haystack) - i
}

func Search(n int, f func(int) bool) int {
	i, j := 0, n

	for i < j {
		h := i + (j-i)/2

		if !f(h) {
			i = h + 1
		} else {
			j = h
		}
	}

	return i
}

func main() {
	grid := [][]int{{1, -1}, {-1, -1}}

	countNegatives(grid)
}
