/**
 * @param {number[]} nums
 * @return {number[]}
 */
 const findDisappearedNumbers2 = function(nums) {
    let counters = [];
    let res = [];
    let count = 0;
    
    for(let i = 0; i < nums.length; i++) {
        count++
        if (!nums.includes(count)) {
            res.push(count)
        }
    }
    
    return res;
};

const findDisappearedNumbers3 = function(nums) {
    let len = nums.length;
    // let diff = Math.abs(len - len2)
    const res = [];
    let i = nums.length;
    while (i > 0) {
        if (!nums.includes(i)) {
            res.push(i);
        }
        
        i--;
    }
    
    return res;
};

// fast
const findDisappearedNumbers = function(nums) {
    const res = [];
    const len = nums.length;
    
    for (let i = 0; i < len; i++) {
        let idx = Math.abs(nums[i]) - 1
        
        if (nums[idx] > 0) {
            nums[idx] = nums[idx] * -1
        }
    }
    
    for (let i = 0; i < len; i++) {
        if (nums[i] > 0) {
            res.push(i+1)
        }
    }
    
    return res;
};