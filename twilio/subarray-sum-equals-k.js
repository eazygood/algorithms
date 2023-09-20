/**
 * @param {number[]} nums
 * @param {number} k
 * @return {number}
 */

const subarraySum = function(nums, k) {
    const map = new Map();
    let currentSum = 0;
    let res = 0;
    // map.set(0, 1);

    for (let num of nums) {
        currentSum += num

        if (currentSum === k) {
            res += 1;
        }

        if (map.has(currentSum - k)) {
            res += map.get(currentSum - k);
        }


        map.set(currentSum, map.has(currentSum) ? map.get(currentSum) + 1 : 1);
    }

    return res;
}

 // time exceeded
const subarraySum2 = function(nums, k) {
    let result = 0;
    for (let i = 0; i < nums.length; i++) {
        let currentSum = nums[i]
        if (currentSum === k) {
                result += 1;
        }
        for (let j = i+1; j < nums.length; j++) {
            currentSum += nums[j];

            if (currentSum === k) {
                result += 1;
            }
        }
    }

    return result;
};