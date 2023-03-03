/**
 * @param {number[]} nums
 * @return {number}
 */
const maxWidthRamp = function(nums) {
    const stack = [];
    let result = 0;

    for (let i = 0; i < nums.length; i++) {
        if (i === 0 || nums[stack.at(-1)] > nums[i]) {
            stack.push(i)
            continue;
        }

        let left = 0;
        let right = stack.length -1;

        while (left < right) {
            const mid = (left + right) / 2 | 0;

            nums[stack[mid]] <= nums[i] ? right = mid : left = mid + 1;
        }

        result = Math.max(result, i - stack[right])
    }

    return result;
};