/**
 * @param {number[][]} image
 * @param {number} sr
 * @param {number} sc
 * @param {number} color
 * @return {number[][]}
 * Time O(mn);
 * Space O(mn);
 */
const floodFill = function(image, sr, sc, color) {
    let m = image.length;
    let n = image[0].length-1
    oldColor = image[sr][sc];

    if (oldColor === color) {
        return image;
    }

    const queue = [[sr, sc]];

    while (queue.length > 0) {
        let [i, j] = queue.shift();
        image[i][j] = color;


        if (i > 0 && image[i-1][j] === oldColor){
            queue.push([i-1, j])
        }

        if (j < image[0].length-1 && image[i][j+1] === oldColor){
            queue.push([i, j+1])
        }

        if (i < image.length-1 && image[i+1][j] === oldColor){
            queue.push([i+1, j])
        }

        if (j > 0 && image[i][j-1] === oldColor){
            queue.push([i, j-1]);
        }
    }

    return image;
}

const floodFill2 = function(image, sr, sc, color) {
    let res = image;
    const dfs = (grid, i, j, oldColor, newColor) => {
        n = grid.length;
        m = grid[0].length;


        if (i < 0 || i >= n || j < 0 || j >= m || grid[i][j] !== oldColor){
            if (res) {
                res = grid;
            }

            return;
        }


        grid[i][j] = color;
        dfs(grid,i+1,j,oldColor, newColor);
        dfs(grid,i-1,j,oldColor, newColor);
        dfs(grid,i,j+1,oldColor, newColor);
        dfs(grid,i,j-1,oldColor, newColor);
    }

    let oldColor = image[sr][sc];
    if (oldColor === color) {
        return image;
    }

    dfs(image, sr, sc, oldColor, color);

    return res;
};