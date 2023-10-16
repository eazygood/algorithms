package graph

import (
	"fmt"
	"math"
)

// not me
func minReorder(n int, connections [][]int) int {
	outEdges := make([][]int, n)
	inEdges := make([][]int, n)

	for _, c := range connections {
		start := c[0]
		end := c[1]

		outEdges[start] = append(outEdges[start], end)
		inEdges[end] = append(inEdges[end], start)
	}

	seen := make([]bool, n)
	ans := 0
	q := []int{0}
	seen[0] = true

	for len(q) > 0 {
		node := q[0]
		q = q[1:]

		for _, next := range inEdges[node] {
			if !seen[next] {
				q = append(q, next)
				seen[next] = true
			}
		}

		for _, next := range outEdges[node] {
			if !seen[next] {
				q = append(q, next)
				ans++
				seen[next] = true
			}
		}
	}

	return ans
}
func minReorder3(n int, connections [][]int) int {
	graph := make([][][]int, n)

	for _, pair := range connections {
		i := pair[0]
		j := pair[1]
		graph[i] = append(graph[i], pair)
		graph[j] = append(graph[j], pair)
	}

	seen := make([]bool, n)

	q := []int{0}
	ans := 0

	fmt.Println(graph)

	for len(q) > 0 {
		x := q[0]
		q = q[1:]

		if seen[x] {
			continue
		}

		seen[x] = true

		for _, node := range graph[x] {

			if node[1] == x && seen[node[0]] {
				ans++
			}

			if node[0] == x {
				q = append(q, node[1])
			} else {
				q = append(q, node[0])
			}
		}
	}

	return ans
}

func minReorder2(n int, connections [][]int) int {
	graph := make([][]int, n)

	for _, pair := range connections {
		i := pair[0]
		j := pair[1]
		graph[i] = append(graph[i], j)
		graph[j] = append(graph[j], -i)
	}

	return dfs(&graph, 0, -1)
}

func dfs(graph *[][]int, i int, parent int) int {
	changes := 0
	for _, to := range (*graph)[i] {
		target := int(math.Abs(float64(to)))

		if target == parent {
			continue
		}

		if to > 0 {
			changes++
		}

		changes += dfs(graph, target, i)
	}

	return changes
}
