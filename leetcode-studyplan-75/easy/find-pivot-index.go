package easy

// almost me
func pivotIndex(nums []int) int {
	leftSum := 0
	sum := 0

	for i := 0; i < len(nums); i++ {
		sum += nums[i]
	}

	for i := 0; i < len(nums); i++ {
		if leftSum == sum-leftSum-nums[i] {
			return i
		}

		leftSum += nums[i]
	}

	return -1
}
