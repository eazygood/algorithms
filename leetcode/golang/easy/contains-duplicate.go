package easy

func containsDuplicate(nums []int) bool {
	m := make(map[int]int)

	for _, n := range nums {
		if _, ok := m[n]; !ok {
			m[n] = 1
			continue
		} else {
			m[n] = m[n] + 1
		}

		if m[n] >= 2 {
			return true
		}

	}

	return false
}
