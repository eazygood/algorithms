package main

func findJudge(N int, trust [][]int) int {
	if N == 1 && len(trust) == 0 {
		return 1
	}

	persons := make([][2]int, N+1)
	judges := []int{}

	for _, citizens := range trust {
		persons[citizens[0]][0]++
		persons[citizens[1]][1]++

		if persons[citizens[1]][1] == N-1 {
			judges = append(judges, citizens[1])
		}
	}

	for _, judge := range judges {
		if persons[judge][0] == 0 {
			return judge
		}
	}

	return -1
}

func main() {
	// trust := [][]int{{1, 2}}
	// N := 2
	// 2
	// [[1,3],[1,4],[2,3],[2,4],[4,3]]
	// trust := [][]int{{1, 3}, {1, 4}, {2, 3}, {2, 4}, {4, 3}}
	// N := 4
	// 3
	// trust := [][]int{{1, 3}, {2, 3}, {3, 1}}
	// N := 3
	// -1
	// trust := [][]int{{1, 2}, {2, 3}}
	// N := 3
	// -1

	trust := [][]int{{}}
	N := 1

	findJudge(N, trust)
}
