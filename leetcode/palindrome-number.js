/**
 * @param {number} x
 * @return {boolean}
 */
 const isPalindrome = function(x) {
    const splitted = x.toString();
    
    for (let i = 0, j = splitted.length-1; i < splitted.length / 2; i++, j--) {
        if (splitted[i] !== splitted[j]) {
            return false;
        }
    }
    
    
    return true;
};


/*
Input: x = 121
Output: true

Input: x = -121
Output: false
Explanation: From left to right, it reads -121. From right to left, it becomes 121-. Therefore it is not a palindrome.

Input: x = 10
Output: false
Explanation: Reads 01 from right to left. Therefore it is not a palindrome.
*/
