/**
 * @param {number[]} nums
 * @param {number} val
 * @return {number}
 */
const removeElement = function(nums, val) {
    // for (let i = 0; i < nums.length; i++) {
    //     if (nums[i] === val) {
    //         nums.splice(i, 1)
    //         i--;
    //     }

    // }

    while (nums.indexOf(val) !== -1) {
        nums.splice(nums.indexOf(val), 1);
    }


    return nums.length
};