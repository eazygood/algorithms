/**
 * @param {string} num
 * @param {number} k
 * @return {string}
 */
 const removeKdigits = function(num, k) {
    let n = num.length;
    
    if (n === k) {
        return res;
    }
    
    
    const stack = [];
    const nums = num.split('').map(a => parseInt(a, 10));
    
    for (let i = 0; i< nums.length; i++) {
        let ch = nums[i];
        while (stack.length > 0 && k >0 && stack[stack.length-1] > ch) {
            stack.pop();
            k = k - 1;
            
           
        } 
        
         if (stack.length > 0 || ch !== 0) {
                stack.push(ch);
        }
        
    }
    
    while (stack.length > 0 && k--) {
        stack.pop();
    }
    
    if (stack.length < 1) {
        return "0"
    }
    
    
    return stack.join('');
};