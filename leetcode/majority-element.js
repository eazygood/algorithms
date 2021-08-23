/**
 * @param {number[]} nums
 * @return {number}
 */
 var majorityElement1 = function(nums) {
    // const sorted = nums.sort((a, b) => b - a);
    
    const majority = nums.length /2 

    
    for (let i = 0; i < nums.length; i++) {
        let count = 0;
        
        for (let j = 0; j < nums.length; j++) {
            if (nums[j] === nums[i]) {
                count += 1;
            }
        }        
        
         if (majority < count) {
            return nums[i]
        }
    }
    
    
    return -1;
};

var majorityElement2 = function(nums) {
    const majority = nums.length / 2 

    const map = {};
    
     for (let i = 0; i < nums.length; i++) {
        let val = nums[i];
        if (map[val]) {
            map[val] += 1
        } else {
            map[val] = 1
        }
    }
    
    
    for (let i in map) {
        console.log(map[i])
        if (map[i] > majority) {
            return i;
        }
    }
    
    
    return -1;
};

var majorityElement = function(nums) {
    nums.sort();
    return nums[nums.length/2];
}