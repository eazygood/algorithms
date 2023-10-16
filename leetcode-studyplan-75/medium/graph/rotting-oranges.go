package graph

// not me
// O(mxn) time and space as we are using BFS (queue)
func orangesRotting(grid [][]int) int {
	q := make([][]int, 0) // queue
	time := 0             // time spent to rotten oranges
	fresh := 0            // count of fresh oranges

	ROWS := len(grid)    // count of rows
	COLS := len(grid[0]) // count of cols

	for r := 0; r < ROWS; r++ { // iterate over rows
		for c := 0; c < COLS; c++ { // iterate over cols
			if grid[r][c] == 1 { // if there is fresh orange in  gred[r][c] increment fresh
				fresh += 1
			}

			if grid[r][c] == 2 { // if there is rooten orange in grid[r][c], then add this orange into the queue
				q = append(q, []int{r, c})
			}
		}
	}

	directions := [][]int{[]int{0, 1}, []int{0, -1}, []int{1, 0}, []int{-1, 0}} // 4-directionall adjacent

	for len(q) != 0 && fresh > 0 { // while queue is not empty and there are still fresh oranges
		time += 1 // increment time

		currLen := len(q) // take len of the existing queue

		for currLen != 0 { // loop through the existing queue length;
			currLen -= 1                 // decrement current length for preventing infinity loop
			rottenOrangeLocation := q[0] // get rotten orange location like row, col
			r := rottenOrangeLocation[0] // ROW
			c := rottenOrangeLocation[1] // COL

			q = q[1:] // remove element from the left of the queue (shift || popleft)

			for _, direction := range directions { // loop over 4-directions
				row := direction[0] + r // get row direction + current row rotten orange location
				col := direction[1] + c // get col direction + current col rotten orange location

				if row < 0 || // if row is out of boundery
					col < 0 || // if col is out of boundery
					row == len(grid) || // if row is the same as length of grid's row
					col == len(grid[0]) || // if col is the same as length of grid's col
					grid[row][col] != 1 { // if there is an empty space at the grid
					continue // if any of those conditions are true, then continue loop
				}

				grid[row][col] = 2             // sets current location in the grid as rotten orange
				q = append(q, []int{row, col}) // add this location row, col in the the queue
				fresh -= 1                     // decrement fresh, as one of the became just recently rotten orange
			}
		}
	}

	if fresh > 0 { // if there are still somewhere fresh orange, and not receable by rotten orange return -1
		return -1
	}

	return time // return time
}
