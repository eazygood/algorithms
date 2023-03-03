/**
 * @param {number[]} nums
 * @param {number} k
 * @return {number}
 */
const countKDifference3 = function(nums, k) { 
	const map = {};

	let count = 0;
	for (let i of nums) {
		if (map[i]) {
			count += map[i];
		}

		map[i - k] = map[i-k] + 1 || 1
		map[i + k] = map[i+k] + 1 || 1
	}

	return count;
}

const countKDifference2 = function(nums, k) { 
   let map = {};
   for (let i of nums) {
	   map[i] = map[i] + 1 || 1
   }

   let pairs = 0;

   for (let i = 0 ; i < nums.length; i++) {
	   if (map[nums[i] - k]) {
		   pairs += map[nums[i] - k];
	   }
   }

   return pairs;
}
const countKDifference = function(nums, k) {
   let n = nums.length;
   let left = 0;
   let right = 1;
   let count = 0;

   while (left < n) {
	   if (right >= n) {
		   left++;
		   right = left;
	   } 
	   const val = Math.abs(nums[left] - nums[right]);
	   if (val === k) {
		   count++;
	   }

	   right++;
   }

   return count;
};