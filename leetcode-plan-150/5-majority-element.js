/**
 * @param {number[]} nums
 * @return {number}
 */
const majorityElement = function(nums) {
    const map = {};

    for (let num of nums) {
        map[num] = map[num] + 1 || 1;
    }

    let sortable = Object.entries(map).sort((a,b) => b[1] - a[1]);

    return sortable[0][0];
};