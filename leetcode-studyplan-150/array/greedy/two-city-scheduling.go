package greedy

import "sort"

func twoCitySchedCost(costs [][]int) int {
	totalCost := 0

	sort.SliceStable(costs, func(i, j int) bool {
		return costs[i][0]-costs[i][1] < costs[j][0]-costs[j][1]
	})

	n := len(costs)

	for i := 0; i < n/2; i++ {
		totalCost += costs[i][0] + costs[n-1-i][1]
	}

	return totalCost
}
