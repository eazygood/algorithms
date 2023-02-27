/**
 * @param {number[][]} grid
 * @return {number}
 */
const minPathSum = function(grid,row = 0, col = 0, memo = {}) {
	const pos = row + ',' + col;

	if (row === grid.length || col === grid[0].length) {
		return Infinity
	}

	if (row === grid.length - 1 && col === grid[0].length - 1) {
		return grid[row][col]
	}

	if (pos in memo) {
		return memo[pos]
	}

	const down = minPathSum(grid, row + 1, col, memo);
	const right = minPathSum(grid, row, col + 1, memo);

	memo[pos] = grid[row][col] + Math.min(down, right)

	return memo[pos];
  
};

const minPathSum2 = function (grid) {
	const row = grid.length;

	if (row < 1) {
	  return 0;
	}
  
	const col = grid[0].length;
  
	if (col < 1) {
	  return 0;
	}
  
  
	for (let i = 0; i < row; i++) {
	  for (let j = 0; j <  col; j++) {
		  if (i === 0 && j === 0) {
			  continue;
		  }
		  const top = grid[i-1] ? grid[i-1][j] : Infinity;
		  const left = grid[i][j-1] || grid[i][j-1] === 0 ? grid[i][j-1] : Infinity
  
		  grid[i][j] = grid[i][j] + Math.min(top, left)
	  }
	}
  
	return grid[row-1][col-1];
};


const grid = [
  [1, 3, 1],
  [1, 5, 1],
  [4, 2, 1],
];

minPathSum(grid);
