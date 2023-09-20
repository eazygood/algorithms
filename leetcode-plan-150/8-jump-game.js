/**
 * @param {number[]} nums
 * @return {boolean}
 */
const canJump = function(nums) {
    let m = 0;
    let n = nums.length;

    for(let i = 0; i < n; i++) {
        if (m < i) {
            return false
        }
        m = Math.max(m, i + nums[i]);
    }


    return true;
};