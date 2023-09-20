/**
 * @param {number[]} nums
 * @param {number} k
 * @return {void} Do not return anything, modify nums in-place instead.
 */
const rotate = function(nums, k) {
    // if k is greate than nums.length then once cycle is completed, that means it will
    // remain the same and we have to remainder shifts
    k %=nums.length;

    let reverse = function(i, j) {
        while (i < j) {
            let tmp = nums[i];
            nums[i] = nums[j];
            nums[j] = tmp;
            i++;
            j--;
        }
    }

    // --->--->
    reverse(0, nums.length-1);
    // ---><---
    reverse(0, k -1);
    // --->--->
    reverse(k, nums.length-1)
}

const rotate3 = function(nums, k) {
    for (let i = nums.length-1;i >=0; i--) {
        nums[i+k] = nums[i];
    }

    for (let j = k-1; j>=0;j--) {
        nums[j] = nums.pop();
    }
};

const rotate2 = function(nums, k) {
    return nums.unshift(...nums.splice(-k % nums.length));
};