package medium

// almost myself
func longestSubarray(nums []int) int {
	if len(nums) < 1 {
		return 0
	}

	j := 0
	count := 0
	maxValue := 0

	for i := 0; i < len(nums); i++ {
		if nums[i] == 0 {
			count++
		}

		for count > 1 {
			if nums[j] == 0 {
				count--
			}

			j++
		}

		maxValue = max(maxValue, i-j)
	}

	return maxValue
}

func max(a, b int) int {
	if a > b {
		return a
	}

	return b
}
