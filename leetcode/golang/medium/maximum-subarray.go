package main

import (
	"fmt"
)

/*
Kadane’s Algorithm
https://levelup.gitconnected.com/kadanes-algorithm-solving-for-maximum-subarray-in-o-n-time-and-o-1-space-776290910090
*/
func main() {
	input := []int{-2, 1, -3, 4, -1, 2, 1, -5, 4}
	res := 6
	// input := []int{-1}
	// res := -1

	o := maxSubArray(input)
	o2 := maxSubArray2(input)

	fmt.Println(o, o2)
	if res == o {
		fmt.Println("Correct")
		return
	}

	fmt.Println("Incorrect")
}

func maxSubArray(nums []int) int {
	globalMax := nums[0]
	localMax := nums[0]

	for _, n := range nums[1:] {
		localMax = max(n, localMax+n)
		globalMax = max(globalMax, localMax)
	}

	return globalMax
}

/*
Devide and Conquer
https://www.youtube.com/watch?v=XoEOBo24brg&ab_channel=JunminLee
*/
func maxSubArray2(nums []int) int {
	right := len(nums) - 1

	return findMaxSubArray(nums, 0, right)
}

func findMaxSubArray(nums []int, left, right int) int {
	if left == right {
		return nums[left]
	}

	mid := (left + right) / 2

	leftMax := findMaxSubArray(nums, left, mid)
	rightMax := findMaxSubArray(nums, mid+1, right)
	midCross := maxCrossing(nums, left, right, mid)

	return max(leftMax, rightMax, midCross)
}

func maxCrossing(nums []int, left, right, mid int) int {
	sum := 0
	leftSum := -1 << 32
	rightSum := -1 << 32

	// from right to left mid point
	for i := mid; i >= left; i-- {
		sum += nums[i]

		leftSum = max(leftSum, sum)
	}

	sum = 0

	// from left to right mid point
	for i := mid + 1; i <= right; i++ {
		sum += nums[i]

		rightSum = max(rightSum, sum)
	}

	return leftSum + rightSum
}

func max(values ...int) int {
	maxVal := values[0]

	for _, v := range values {
		if v > maxVal {
			maxVal = v
		}
	}

	return maxVal
}
