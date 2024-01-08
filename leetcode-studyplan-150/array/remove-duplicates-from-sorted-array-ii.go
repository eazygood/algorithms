package array

func removeDuplicates(nums []int) int {
	gap := 0

	for _, num := range nums {
		if gap == 0 || gap == 1 || nums[gap-2] != num {
			nums[gap] = num
			gap++
		}
	}

	return gap
}
