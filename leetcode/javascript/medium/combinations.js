/**
 * @param {number} n
 * @param {number} k
 * @return {number[][]}
 * Time O(k * (n!/(n-k)!) * !k)
 * Space O(k * (n!/(n-k)!) * !k)
 */
const combine = function(n, k) {
    const result = [];

    const dfs = (index, current) => {
        if (current.length === k) {
            result.push([...current]);
        }

        for (let i = index; i <=n; i++) {
            current.push(i);
            //recurse
            dfs(i+1, current);

            // backtrack
            current.pop();
        }
    }

    dfs(1, []);

    return result;
};