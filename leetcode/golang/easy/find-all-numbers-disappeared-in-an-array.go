package easy

import "sort"

func findDisappearedNumbers(nums []int) []int {
	sort.Ints(nums)
	n := len(nums)
	m := make(map[int]int, n)

	for i := 1; i < n+1; i++ {
		m[i] = 0
	}

	for _, n := range nums {
		m[n] = m[n] + 1
	}

	// fmt.Println(m)

	res := make([]int, 0)

	for k, v := range m {
		if v == 0 {
			res = append(res, k)
		}
	}

	return res
}

func remove(s []int, i int) []int {
	s[i] = s[len(s)-1]

	return s[:len(s)-1]
}
