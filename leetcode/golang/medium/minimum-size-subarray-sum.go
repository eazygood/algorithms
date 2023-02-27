package medium

import "math"

func minSubArrayLen(target int, nums []int) int {
	if len(nums) < 1 {
		return 0
	}

	currSum := 0
	start := 0
	minCount := math.MaxInt

	for i := range nums {
		currSum += nums[i]

		for currSum >= target {
			minCount = min(minCount, i-start+1)
			currSum -= nums[start]
			start += 1
		}
	}

	if minCount == math.MaxInt {
		return 0
	}

	return minCount
}

func min(a, b int) int {
	if a < b {
		return a
	}

	return b
}
