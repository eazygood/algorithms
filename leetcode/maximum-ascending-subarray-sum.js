/**
 * @param {number[]} nums
 * @return {number}
 */
 var maxAscendingSum2 = function(nums) {
    let res = 0;
    let tmp = [];
    
    for (let i = 0; i < nums.length; i++) {
        let next = nums[i+1] || 0;
        tmp.push(nums[i]);

        if (nums[i] === next || nums[i] > next) {
                       
            let a =  tmp.reduce((a,b) => a+b, 0)
            
            if (a > res) {
                res = a;
            }
            tmp = [];
        }
        
    }
    
    return res;
};

var maxAscendingSum = function(nums) {
    let temp = nums[0];
    let res = 0;
    
    for (let i = 1; i < nums.length; i++) {
        if (nums[i] > nums[i-1]) {
            temp += nums[i];
        } else {
            res = res > temp ? res : temp;
            temp = nums[i]
        }
    }
    
    return res > temp ? res : temp;
};

/*
Input: nums = [10,20,30,5,10,50]
Output: 65
Explanation: [5,10,50] is the ascending subarray with the maximum sum of 65.
*/