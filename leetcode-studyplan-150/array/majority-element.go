package array

func majorityElement(nums []int) int {
	m := make(map[int]int, 0)
	res := 0
	appears := 0

	for _, num := range nums {
		if _, ok := m[num]; !ok {
			m[num] = 1
		} else {
			m[num] += 1
		}

		n := m[num]

		if int((len(nums)/2)) < n && appears < n {
			appears = n
			res = num
		}
	}

	return res
}
