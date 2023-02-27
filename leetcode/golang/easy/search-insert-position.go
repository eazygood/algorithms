package easy

import "sort"

func searchInsert2(nums []int, target int) int {
	left := 0
	right := len(nums) - 1

	for left <= right {
		mid := (left + right) / 2

		if nums[mid] < target {
			left = mid + 1
		} else {
			right = mid - 1
		}

	}

	return left
}

func searchInsert(nums []int, target int) int {
	return sort.SearchInts(nums, target)
}
