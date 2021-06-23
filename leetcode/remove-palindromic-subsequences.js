/**
 * @param {string} s
 * @return {number}
 */
 const removePalindromeSub = function(s) {
    if (s === '') {
        return 0;   
    }
    
    if (fastestIsPalindrome(s)) {
        return 1;
    }
    
    
    let ok = 1;
    for (let i = 0; i < s.length-1; i++) {
        if (s[i] !== s[i+1]) {
            ok = 0;
            break;
        }
        
    }
    
	return ok === 0 ? 2 : 1
};

function isPalindrome(s, i) {
    return (i = i || 0) < 0 || i >= s.length>>1 || s[i] == s[s.length - i - 1] && isPalindrome(s, ++i)
}

function fastestIsPalindrome(str) {
    let len = Math.floor(str.length / 2);

    for (let i = 0; i < len; i++) {
        if (str[i] !== str[str.length - i - 1]) {
            return false;
        }
    }
    
    return true;
}


function sugarIsPalindrome(str) {
    return str === str.split('').reverse().join('');
}

/*
Input: s = "ababa"
Output: 1
Explanation: s is already a palindrome, so its entirety can be removed in a single step.

Input: s = "abb"
Output: 2
Explanation: "abb" -> "bb" -> "". 
Remove palindromic subsequence "a" then "bb".

Input: s = "baabb"
Output: 2
Explanation: "baabb" -> "b" -> "". 
Remove palindromic subsequence "baab" then "b".
*/