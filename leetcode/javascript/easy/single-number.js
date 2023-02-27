/**
 * @param {number[]} nums
 * @return {number}
 */
const singleNumber = function(nums) {
    const map = {};

    for (let num of nums) {
        map[num] = map[num] + 1 || 1;
    }

    for (let n in map) {
        if (map[n] === 1) {
            return n;
        } 
    }

    return -1
};

// old one
var singleNumber2 = function(nums) {
    const map = new Map()
    
    for (let i= 0; i < nums.length; i++) {
        let num = nums[i];
        if (!map.has(num)) {
            map.set(num, 1)
        } else {
            let t = map.get(num);
            t = t + 1;
            map.set(num, t);
        }
    }
    
    let res = -1;
    
    map.forEach((el, i) => {
        
        if (el === 1) {
            res = i
            
            return;
        }
        
    })
    
    return res;
};