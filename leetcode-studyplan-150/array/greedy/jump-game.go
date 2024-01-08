package greedy

func canJump(nums []int) bool {
	n := len(nums) - 1
	target := nums[n]

	for i := n; i >= 0; i-- {
		if target <= i+nums[i] {
			target = i
		}
	}

	if target == 0 {
		return true
	}

	return false
}
