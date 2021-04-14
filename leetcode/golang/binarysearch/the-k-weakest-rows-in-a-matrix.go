package main

import (
	"sort"
)

func kWeakestRows(mat [][]int, k int) []int {
	weakest := [][]int{}
	countSoldiers := 0

	for i, m := range mat {
		for _, n := range m {
			if n == 1 {
				countSoldiers++
			}
		}

		weakest = append(weakest, []int{countSoldiers, i})

		countSoldiers = 0
	}

	sort.Slice(weakest, func(i, j int) bool {
		for x := range weakest[i] {
			if weakest[i][x] == weakest[j][x] {
				continue
			}

			return weakest[i][x] < weakest[j][x]
		}

		return false
	})

	res := []int{}

	for i, x := range weakest {
		if i == k {
			break
		}
		res = append(res, x[1])
	}

	return res
}

func main() {
	mat := [][]int{{1, 1, 0, 0, 0},
		{1, 1, 1, 1, 0},
		{1, 0, 0, 0, 0},
		{1, 1, 0, 0, 0},
		{1, 1, 1, 1, 1}}

	k := 3

	kWeakestRows(mat, k)
}
