package medium

// not me
func productExceptSelf(nums []int) []int {
	answers := make([]int, len(nums))

	prefix := 1
	for i := 0; i < len(nums); i++ {
		answers[i] = prefix
		prefix *= nums[i]
	}

	postfix := 1
	for i := len(nums) - 1; i >= 0; i-- {
		answers[i] *= postfix
		postfix *= nums[i]
	}

	return answers
}
