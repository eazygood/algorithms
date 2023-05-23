/**
 * @param {number[][]} grid
 * @return {number}
 * 
 * Time O(n^n)
 * Space O(mn)
 */
const maxAreaOfIsland = function(grid) {
    let res = 0;

    const dfs = (grid, i, j) => {
        if (i < 0 || i >=grid.length || j < 0 || j >= grid[i].length || !grid[i][j]) {
            return 0
        }

        grid[i][j] = 0;
        let count = 1

        count += dfs(grid, i+1, j);
        count += dfs(grid, i-1, j);
        count += dfs(grid, i, j+1 );
        count += dfs(grid, i, j-1);

        return count
    }

    for (let i = 0; i < grid.length; i++) {
        for (let j = 0; j < grid[i].length; j++) {
            if (grid[i][j] === 1) {
                res = Math.max(res, dfs(grid, i, j));
            }
        }
    }


    return res;
};