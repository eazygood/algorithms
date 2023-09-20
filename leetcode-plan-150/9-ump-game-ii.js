/**
 * BFS O(n)
 * @param {number[]} nums
 * @return {number}
 */
const jump = function(nums) {
    let res = 0;
    let left = 0;
    let right = 0;

    while (right < nums.length-1) {
        let farthest = 0;
        let i = left;
        while (i < right + 1) {
            farthest = Math.max(farthest, i + nums[i])
            i++;
        }

        left = right + 1;
        right = farthest;
        res += 1;
    }

    return res;
};