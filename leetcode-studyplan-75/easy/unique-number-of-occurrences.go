package easy

func uniqueOccurrences(arr []int) bool {
	m := make(map[int]int)

	for _, num := range arr {
		m[num]++
	}

	c := make(map[int]struct{})

	for _, v := range m {
		if _, ok := c[v]; ok {
			return false
		}

		c[v] = struct{}{}
	}

	return true
}

func uniqueOccurrences2(arr []int) bool {
	m := make(map[int]int)

	for _, num := range arr {
		if _, ok := m[num]; !ok {
			m[num] = 1
		} else {
			m[num] = m[num] + 1
		}
	}

	occ := []int{}
	for _, val := range m {
		if Contains(occ, val) {
			return false
		} else {
			occ = append(occ, val)
		}
	}

	return true
}

func Contains[T comparable](s []T, e T) bool {
	for _, v := range s {
		if v == e {
			return true
		}
	}
	return false
}
