package main

import "fmt"

func dfs(grid [][]int, visited [][]bool, i, j int) int {
	fmt.Println(j)
	if visited[i][j] {
		return 0
	}

	if grid[i][j] == 0 {
		return 0
	}

	count := 1
	visited[i][j] = true

	for x := 0; x < len(grid); x++ {
		count += dfs(grid, visited, x, j)
	}

	for y := 0; y < len(grid[0]); y++ {
		count += dfs(grid, visited, i, y)
	}

	return count
}

func countServers(grid [][]int) int {
	m := len(grid)
	n := len(grid[0])
	res := 0

	visited := make([][]bool, m)

	for k := 0; k < len(visited); k++ {
		visited[k] = make([]bool, n)
	}

	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			if grid[i][j] == 1 {
				val := dfs(grid, visited, i, j)
				if val != 1 {
					res += val
				}
				visited[i][j] = true
			}
		}
	}

	return res
}

func main() {
	// grid := [][]int{{1, 0}, {0, 1}}
	// output: 0
	// grid := [][]int{{1, 1, 0, 0}, {0, 0, 1, 0}, {0, 0, 1, 0}, {0, 0, 0, 1}}
	// output: 4

	grid := [][]int{{1, 0}, {1, 1}}
	// output: 3
	countServers(grid)
}
