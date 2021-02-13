/*
Input: nums = [1,2,3,1,1,3]
Output: 4
Explanation: There are 4 good pairs (0,3), (0,4), (3,4), (2,5) 0-indexed.
*/

let nums = [1,2,3,1,1,3];
nums = [1,1,1,1];
nums = [1,2,3];

/**
 * @param {number[]} nums
 * @return {number}
 */
const numIdenticalPairs = (nums) => {
	const totalPairs = []
    for (let i = 0; i < nums.length; i++) {
		let pairs = []
		for (let j = i + 1; j < nums.length; j++) {
			if (nums[i] === nums[j] && i < j){
				pairs.push(i, j)
				totalPairs.push(pairs)
				pairs = [];	
			}
		}
	}

	return totalPairs.length
};

numIdenticalPairs(nums);