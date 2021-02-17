
let nums = [8,1,2,2,3];
nums = [6,5,4,8]
nums = [7,7,7,7]
/**
 * @param {number[]} nums
 * @return {number[]}
 */
const smallerNumbersThanCurrent = (nums) => {
	const smaller = [];
	let counter = 0;
    for (let i = 0; i < nums.length; i++) {
		for (let j = 0; j < nums.length; j++) {
			if (j !== i && nums[j] < nums[i]) {
				counter++
			}
		}

		smaller.push(counter)
		counter = 0;
	}

	return smaller;
};

// fastest
const smallerNumbersThanCurrent = (nums) => {
	const sorted = [...nums].sort((a, b) => a -b);
	return nums.map((a) => sorted.indexOf(a))
};

smallerNumbersThanCurrent(nums);