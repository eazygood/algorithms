package main

import (
	"fmt"
)

func main() {
	arr := []int{1, 2}
	k := 3
	// arr := []int{1, -2, 1}
	// k := 5
	// arr := []int{-1, -2}
	// k := 7

	o := kConcatenationMaxSum(arr, k)
	fmt.Println("answer:", o)
}

func kConcatenationMaxSum(arr []int, k int) int {
	MOD := 1e9 + 7
	totalSum := 0
	localMax := 0
	globalMax := 0

	// Kadane's algorithms
	//leetcode.com/problems/maximum-subarray/
	for _, n := range arr {
		totalSum += n
		localMax = max(n, localMax+n)
		globalMax = max(localMax, globalMax)
	}

	/*
		If k is 1, we dont need to check for second concat.
		Or if globalMax is still 0, all numbers were negative,
		so max sum will be subarray of length 0 = 0
	*/
	if k == 1 || globalMax == 0 {
		return globalMax % int(MOD)
	}

	/*
		Calculate max sum of concatenating twice for case [1,-2,1]
		where max sum is formed from end of first with beginning of second.
	*/

	for _, n := range arr {
		localMax = max(n, localMax+n)
		globalMax = max(localMax, globalMax)
	}

	if totalSum > 0 {
		globalMax += (k - 2) * totalSum
	}

	return globalMax % int(MOD)
}

func max(x, y int) int {
	if x > y {
		return x
	}

	return y
}
