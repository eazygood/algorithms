/**
 * @param {number} x
 * @return {number}
 */
 var reverse = function(x) {
    let splitted = x.toString().split('');
    let minus = splitted[0];
    let number = parseInt(splitted.reverse().join(''));
    
    if (number > 2147483648 || -2147483648  > number) {
        return 0
    }
    
    if (minus === '-') {
        return minus + number;
    }    
    
    return number;
};


/*
Input: x = 123
Output: 321

Input: x = -123
Output: -321

Input: x = 120
Output: 21
*/