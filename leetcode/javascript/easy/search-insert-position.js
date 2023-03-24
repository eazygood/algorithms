/**
 * @param {number[]} nums
 * @param {number} target
 * @return {number}
 */

var searchInsert = function(nums, target) {
    let left = 0;
    let right = nums.length - 1;
    
    while (left <= right) {
        let mid = Math.floor((left + right) / 2);
        
        if (nums[mid] < target) {
            left = mid + 1
        } else {
            right = mid - 1
        }
    }
    
    return left
}
var searchInsert2 = function(nums, target) {
    let min = 0;
    let max = nums.length - 1;
    let mid;

    if (target < nums[0]) {
        return 0;
    }

    if (target > nums[max]) {
        return max + 1;
    }

    while (min <= max) {
        mid = Math.floor((max + min) / 2);

        if (nums[mid] === target) {
            return mid;
        }

        if (nums[mid] < target) {
            min = mid + 1;
        } else {
            max = mid - 1;
        }
    }

    return min;
};