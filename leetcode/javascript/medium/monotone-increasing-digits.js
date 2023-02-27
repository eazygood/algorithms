/**
 * @param {number} n
 * @return {number}
 */
 const monotoneIncreasingDigits = function(n) {
    const nums = n.toString().split('')

    for (let i = 0; i < nums.length-1; i++) {
        if (nums[i] > nums[i + 1]) {
              let key = nums.indexOf(nums[i])
                let res = n.toString().substring(0, key + 1);

                res -= 1;
                res = res.toString().padEnd(nums.length, '9')

                return res;
        }
        
      
    }
    
    return n;
};