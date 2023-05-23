/**
 * @param {number[]} nums
 * @return {number}
 */
const removeDuplicates = function(nums) {
	let gap = 0;
 
	for (let i = 0; i < nums.length; i++) {
		if (nums[i] === nums[i+2]) {
			gap++;
		} else {
			nums[i-gap] = nums[i];
		}
	}
 
	return nums.length - gap;
 };