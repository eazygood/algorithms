package easy

// myself
func findDifference(nums1 []int, nums2 []int) [][]int {
	m1 := make(map[int]int)
	m2 := make(map[int]int)

	for _, i := range nums2 {
		if Contains(nums1, i) {

			continue
		}

		if _, ok := m2[i]; !ok {
			m2[i] = i
		}
	}

	for _, i := range nums1 {
		if Contains(nums2, i) {
			continue
		}

		if _, ok := m1[i]; !ok {
			m1[i] = i
		}
	}

	k1 := make([]int, 0, len(m1))
	for k := range m1 {
		k1 = append(k1, k)
	}

	k2 := make([]int, 0, len(m2))
	for k := range m2 {
		k2 = append(k2, k)
	}

	return [][]int{k1, k2}
}

func Contains[T comparable](s []T, e T) bool {
	for _, v := range s {
		if v == e {
			return true
		}
	}
	return false
}
