/*
Given an array nums. We define a running sum of an array as runningSum[i] = sum(nums[0]…nums[i]).
Return the running sum of nums.
*/

let nums = [1,2,3,4];
// nums = [1,1,1,1,1];

const runningSum = function(nums) {
  const agg = [];
  let sum = 0;
  for (let i = 0; i <= nums.length-1; i++) {
		// const res = nums.slice(0, i).reduce((a, b) => a + b)
		sum += nums[i]
		agg.push(sum);

  }

  return agg;
};

runningSum(nums);