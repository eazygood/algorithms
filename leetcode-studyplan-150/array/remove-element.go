package array

import "sort"

func removeElement(nums []int, val int) int {
	c := len(nums)

	for i, num := range nums {
		if num == val {
			nums[i] = 101
			c--
		}
	}

	sort.Ints(nums)

	return c
}

func removeElement2(nums []int, val int) int {
	idx := 0

	for _, num := range nums {
		if num != val {
			nums[idx] = num
			idx += 1
		}
	}

	return idx
}
