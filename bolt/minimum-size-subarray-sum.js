/**
 * @param {number} target
 * @param {number[]} nums
 * @return {number}
 */
const minSubArrayLen = function(target, nums) {
    if (nums.length < 1) {
        return 0
    }

    let left = 0;
    let valSum = 0;
    let res  = Number.MAX_VALUE;

    for (let i = 0; i < nums.length; i++) {
        valSum += nums[i];

        while (valSum >= target) {
            res = Math.min(res, i + 1 - left);

            valSum -= nums[left];
            left++;
        }
    }


    if (res === Number.MAX_VALUE) {
        return 0;
    }

	return res;
};