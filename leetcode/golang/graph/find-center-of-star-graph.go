package main

func findCenter(edges [][]int) int {

	centerOne := edges[0][0]
	centerTwo := edges[0][1]

	balanceOne := 0
	balanceTwo := 0

	for i, edge := range edges {
		if i == 0 {
			continue
		}

		if centerOne == edge[0] {
			balanceOne++
		}

		if centerTwo == edge[1] {
			balanceTwo++
		}
	}

	if balanceOne > balanceTwo {
		return centerOne
	}

	return centerTwo
}

func main() {
	edges := [][]int{{1, 2}, {2, 3}, {4, 2}}
	findCenter(edges)
}
