/**
 * @param {number[]} nums
 * @return {number[]}
 */
const leftRigthDifference = function(nums) {
    const ans = [];
    let sumNums = 0;
    let leftSum = 0;

    for (let i = 0 ; i < nums.length; i++) {
        sumNums += nums[i];
    }

    for (let i = 0; i < nums.length; i++) {
        ans.push(Math.abs(leftSum - (sumNums - nums[i])));
        sumNums -= nums[i];
        leftSum += nums[i]
    }


    return ans;
}

var leftRigthDifference2 = function(nums) {
    let left = [0];
    let right = [0];
    let ans = [];

    for (let i =0, j = nums.length-1; i < nums.length-1; i++, j--) {
      let tmp2 = left[i] + nums[i];
      let tmp = right[i] + nums[j];
      left.push(tmp2);
      right.push(tmp);
    }

    right.reverse();
    for (let i = 0; i < left.length; i++) {
        ans.push(Math.abs(left[i] - right[i]))
    }

    return ans;
};