/**
 * @param {number[][]} mat
 * @return {number[][]}
 */
const updateMatrix = function(mat) {
    const m = mat.length;
    const n = mat[0].length;

    const queue = [];

    const ans = Array(m).fill().map(() => Array(n).fill());

    const directions = [(1,0),(-1,0),(0,1),(0,-1)];

    for (let i =0; i < m; i++) {
        for (let j = 0; j < n; j++) {
            if (mat[i][j] === 0) {
                ans[i][j] = 0;
                queue.push([i,j])
            }
        }
    }

    while (queue.length) {
        const [x, y] = queue.shift();

        // up
        if (x-1 >= 0 && ans[x-1][y] === undefined)  {
            queue.push([x-1, y])
            ans[x-1][y] = ans[x][y] + 1
        }

        //left
        if (y-1 >= 0 && ans[x][y-1] === undefined)  {
            queue.push([x, y-1])
            ans[x][y-1] = ans[x][y] + 1
        }


        //down
        if (x+1 < m && ans[x+1][y] === undefined)  {
            queue.push([x+1, y])
            ans[x+1][y] = ans[x][y] + 1
        }

        // right
        if (y+1 < n && ans[x][y+1] === undefined)  {
            queue.push([x,y+1])
            ans[x][y+1] = ans[x][y] + 1
        }
    }

    return ans
};