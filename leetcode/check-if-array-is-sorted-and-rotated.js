/*
Given an array nums, return true if the array was originally sorted in non-decreasing order, then rotated some number of positions (including zero). Otherwise, return false.
There may be duplicates in the original array.
Note: An array A rotated by x positions results in an array B of the same length such that A[i] == B[(i+x) % A.length], where % is the modulo operation.
*/

let nums = [3,4,5,1,2] // true 
// nums = [2,1,3,4] // false
// nums = [1,1,1] // true
// nums = [1,2,3] // true
/**
 * @param {number[]} nums
 * @return {boolean}
 */
const check = function(nums) {
	let k = 0;
	let len = nums.length;

	for (let i = 0; i < len; i++) {
		console.log(nums[i]);
		console.log(nums[(i+1) % len]);
		console.log(nums[i] > nums[(i+1) % len]);
		if (nums[i] > nums[(i+1) % len]) {
			k++;
		}

		if (k > 1) {
			return false;
		}
	}

	return true;
};

console.log(check(nums));