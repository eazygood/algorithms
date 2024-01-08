package greedy

import "sort"

func numRescueBoats(people []int, limit int) int {
	sort.Ints(people)

	left := 0
	right := len(people) - 1
	numOfBoats := 0

	for left <= right {
		if people[left]+people[right] <= limit {
			left++
			right--
		} else {
			right--
		}

		numOfBoats++
	}

	return numOfBoats
}
