/**
 * @param {number[]} nums
 * @param {number} target
 * @return {number[][]}
 */
 const fourSum = function(nums, target) {
    const n = nums.length;
    
    if (n < 1) {
        return [];
    }
    
    nums.sort((a,b) => a- b);
    
    const res = [];
    for (let i = 0; i < n-3;  i++) {
        if (i > 0 && nums[i] === nums[i - 1]) {
            continue;
        }
        
        for (let j = i + 1; j < n-2;  j++) {
            if (j > i + 1 && nums[j] === nums[j-1]) {
                continue;
            }
            
            let left = j + 1;
            let right = n - 1;
            
            while (left < right) {
                let sum = nums[i] + nums[j] + nums[left] + nums[right];
                
                
                if (sum === target) {
                    res.push([nums[i], nums[j], nums[left], nums[right]]);
                    
                    left++;
                    right--;
                    
                    while (nums[left] === nums[left - 1]){
                        left++
                    }
                    
                    while ( nums[right] === nums[right + 1]){
                        right--
                    }
                    
                   
                    
                } else if (sum < target) {
                    left++;
                } else {
                    right--;
                }
            }
        }
    }
    
    return res;
};

/*
[-2,-1,-1,1,1,2,2]
0
[[-2,-1,1,2],[-1,-1,1,1]]

Input: nums = [1,0,-1,0,-2,2], target = 0
Output: [[-2,-1,1,2],[-2,0,0,2],[-1,0,0,1]]

Input: nums = [2,2,2,2,2], target = 8
Output: [[2,2,2,2]]
*/