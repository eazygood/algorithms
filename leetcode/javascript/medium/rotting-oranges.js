/**
 * @param {number[][]} grid
 * @return {number}
 * Time: O(n*m)
 * Space: O(n*m)
 */
var orangesRotting = function(grid) {
    const queue = [];
    const rows = grid.length;
    const cols = grid[0].length;
    let time = 0;
    let fresh = 0;


    for (let r = 0; r < rows; r++) {
        for (let c = 0; c < cols; c++) {
            if (grid[r][c] === 1) {
                fresh += 1;
            }

            if (grid[r][c] === 2) {
                queue.push([r, c]);
            }
        }
    }


    const directions = [[0,1],[0,-1], [1,0], [-1,0]];

    while (queue.length && fresh) {
        time +=1;
        let curLen = queue.length;

        while (curLen--) {
            const [r, c] = queue.shift();

            for (const [dr,dc] of directions) {
                const row  = dr + r;
                const col = dc + c;

                if (row < 0 || 
                    col < 0 || 
                    row >= grid.length || 
                    col >= grid[0].length || 
                    grid[row][col] !== 1) {
                    continue;
                }
                grid[row][col] = 2;
                queue.push([row, col])
                fresh -= 1;
            }
        }

    }

    return fresh === 0 ? time : -1;
};