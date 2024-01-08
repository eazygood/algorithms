package array

func removeDuplicates(nums []int) int {
	prev := nums[0]
	idx := 1

	for i := 1; i < len(nums); i++ {
		if nums[i] != prev {
			nums[idx] = nums[i]
			idx++
		}

		prev = nums[i]
	}

	return idx
}

func removeDuplicates2(nums []int) int {
	m := make(map[int]bool, 0)
	idx := 0

	for _, num := range nums {
		if _, ok := m[num]; !ok {
			m[num] = true
			nums[idx] = num
			idx++
		}
	}

	return idx
}
