/**
 * @param {number} target
 * @param {number[]} nums
 * @return {number}
 */
const minSubArrayLen = function(target, nums) {
    if (nums.length < 1) {
        return 0;
    }

    let n = nums.length;
    let left = 0;
    let right = 0;
    let sum = 0;
    let shortest = Number.MAX_VALUE

    while(right < n) {
        sum += nums[right];

        if (sum >= target) {
            while (sum >= target) {
                sum -= nums[left];
                left++;
            }

            shortest = Math.min(shortest, right - left + 2);
        }

        right++;
    }

    return shortest === Number.MAX_VALUE ? 0: shortest
}

const minSubArrayLen2 = function(target, nums) {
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