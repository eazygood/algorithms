package main

func islandPerimeter(grid [][]int) int {
	area := 0

	for i := 0; i < len(grid); i++ {
		for j := 0; j < len(grid[0]); j++ {
			if grid[i][j] == 1 {
				dfs(grid, i, j, &area)
			}
		}
	}

	return area
}

func dfs(grid [][]int, row, col int, area *int) {
	if row < 0 || col < 0 || row > len(grid)-1 || col > len(grid[0])-1 ||
		grid[row][col] == -1 || grid[row][col] == 0 {
		return
	}

	grid[row][col] = -1

	// travel to the left col -1
	if (col-1 >= 0 && grid[row][col-1] == 0) || (col-1 < 0) {
		*area += 1
	}

	// travel to the right col + 1
	if (col+1 <= len(grid[0])-1 && grid[row][col+1] == 0) || (col+1 > len(grid[0])-1) {
		*area += 1
	}

	// travel to the bottom row + 1

	if (row+1 <= len(grid)-1 && grid[row+1][col] == 0) || (row+1 > len(grid)-1) {
		*area += 1
	}

	// travel to the top row -1
	if (row-1 >= 0 && grid[row-1][col] == 0) || (row-1 < 0) {
		*area += 1
	}

	dfs(grid, row, col+1, area)
	dfs(grid, row, col-11, area)
	dfs(grid, row+1, col, area)
	dfs(grid, row-1, col, area)
}
