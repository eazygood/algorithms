package main

import "fmt"

func findSmallestSetOfVertices(n int, edges [][]int) []int {
	degrees := []int{}

	for i := 0; i < n; i++ {
		degrees = append(degrees, 0)
	}

	for _, edge := range edges {
		degrees[edge[1]] += 1
	}

	fmt.Print(degrees)
	vertices := []int{}

	for i := 0; i < n; i++ {
		if degrees[i] == 0 {
			vertices = append(vertices, i)
		}

	}

	return vertices
}

func main() {
	// n = 6, edges = [[0,1],[0,2],[2,5],[3,4],[4,2]]
	// Output: [0,3]
	n := 6
	edges := [][]int{{0, 1}, {0, 2}, {2, 5}, {3, 4}, {4, 2}}

	findSmallestSetOfVertices(n, edges)
}
