/**
 * @param {number[]} nums
 * @param {number} k
 * @return {boolean}
 * O(2^(k*n)) - time
 * O(n) - space
 */
const canPartitionKSubsets = function(nums, k) {
    const sum = nums.reduce((a, b) => a + b, 0);

	// if remider occurs, does not make sense to continue finding subset
    if (sum % k !== 0) {
        return false;
    }

    nums.sort((a,b) => b - a);

	// used to find sum of each subset
    const target = sum / k;
    const used = new Array(nums.length).fill(false);

    const backtrack = (i, k, subsetSum) => {
        if (k === 0) {
            return true;
        }

        if (subsetSum === target) {
            return backtrack(0, k - 1, 0)
        }

        for (let j = i; j < nums.length; j++) {
            if (used[j] || subsetSum + nums[j] > target) {
                continue;
            }

            used[j] = true;

            if (backtrack(j + 1, k, subsetSum + nums[j])) {
                return true;
            }

            used[j] = false
        }

        return false;
    }

    return backtrack(0, k, 0)
};