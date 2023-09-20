/**
 * @param {number[]} nums
 * @param {number} k
 * @return {number}
 */
var findPairs = function(nums, k) {
    let map = {};
    let count = 0;
    for (let i = 0; i < nums.length; i++) {
        map[nums[i]] = (map[nums[i]] || 0) + 1
    }

    Object.keys(map).forEach((key) => {
        if (k !== 0) {
            let secondNum = +k + +key
            if (map[secondNum] !== undefined) {
                count++
            }
        } else {
            if (map[key] >= 2) count++;
        }
    })

    return count;
};