package medium

// almost me
func longestOnes(nums []int, k int) int {
	if len(nums) < 1 {
		return 0
	}

	i := 0
	maxValue := 0
	zeroCount := 0

	for j := 0; j < len(nums); j++ {
		if nums[j] == 0 {
			zeroCount++
		}

		for zeroCount > k {
			if nums[i] == 0 {
				zeroCount--
			}

			i++
		}

		maxValue = max(maxValue, j-i+1)
	}

	return maxValue
}

func max(a, b int) int {
	if a > b {
		return a
	}

	return b
}
