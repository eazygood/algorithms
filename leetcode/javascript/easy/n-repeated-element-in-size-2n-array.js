/**
 * @param {number[]} nums
 * @return {number}
 */
const repeatedNTimes = function(nums) {
    const map = {};

    let res = 0;
    for (let num of nums) {
        map[num] = map[num] + 1 || 1;

        if (map[num] > 1) {
            res = num;
            break;
        }
    }

    return res;
};