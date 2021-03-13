package main

import (
	"fmt"
	"sort"
)

func calculateByEven(x int) int {
	return x / 2
}

func calculateByOdd(x int) int {
	return x*3 + 1
}

func calculateOddEven(x int, count int) int {
	t := 1
	if x%2 == 0 {
		t = calculateByEven(x)
	} else {
		t = calculateByOdd(x)
	}

	if t != 1 {
		count++
		return calculateOddEven(t, count)
	}

	return count
}

func getKth(lo int, hi int, k int) int {

	findNumRange := func(start, end int) []int {
		num := []int{}
		for i := start; i <= end; i++ {
			num = append(num, i)
		}

		return num
	}

	nums := findNumRange(lo, hi)

	var steps [][]int
	count := 1
	for _, num := range nums {
		t := calculateOddEven(num, count)
		steps = append(steps, []int{num, t})
	}

	sort.Slice(steps, func(i, j int) bool {
		for range steps {
			if steps[i][1] == steps[j][1] {
				return steps[i][0] < steps[j][0]
			}

			return steps[i][1] < steps[j][1]
		}
		return false
	})

	fmt.Print(steps[k-1])
	return steps[k-1][0]
}

func main() {
	/*
		Input: lo = 12, hi = 15, k = 2
		Output: 13
		Explanation: The power of 12 is 9 (12 --> 6 --> 3 --> 10 --> 5 --> 16 --> 8 --> 4 --> 2 --> 1)
		The power of 13 is 9
		The power of 14 is 17
		The power of 15 is 17
		The interval sorted by the power value [12,13,14,15]. For k = 2 answer is the second element which is 13.
		Notice that 12 and 13 have the same power value and we sorted them in ascending order. Same for 14 and 15.
	*/
	lo := 1
	hi := 1000
	k := 777
	// output: 570
	getKth(lo, hi, k)
}
