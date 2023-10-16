package bits

// me
func singleNumber(nums []int) int {
	res := 0
	for _, num := range nums {
		res = res ^ num
	}

	return res
}

func singleNumber3(nums []int) int {
	m := make(map[int]int, len(nums)/2)

	for _, n := range nums {
		m[n]++

		if m[n] > 1 {
			delete(m, n)
		}
	}

	for k := range m {
		return k
	}

	return -1
}

func singleNumber2(nums []int) int {
	m := make(map[int]int, 0)

	for _, n := range nums {
		if _, ok := m[n]; !ok {
			m[n] = 1
		} else {
			m[n] = m[n] + 1
		}
	}

	for k, v := range m {
		if v == 1 {
			return k
		}
	}

	return -1
}
