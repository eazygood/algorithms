/**
 * @param {number[][]} grid
 * @return {number}
 */
const minPathSum = function (grid) {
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
