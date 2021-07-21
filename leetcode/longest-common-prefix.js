/**
 * @param {string[]} strs
 * @return {string}
 */
 const longestCommonPrefix = function(strs) {
    if (strs.length < 1) {
        return '';
    }
    
    // sort asc 
    strs.sort((a, b) => a.length-b.length);
    
    // get smallest word
    let splittedSmallestWord = strs.reduce((a, b) => a.length <= b.length ? a : b).split('');
    let prefix = '';
    
    for (let i = 0; i < splittedSmallestWord.length; i++) {
        const char = splittedSmallestWord[i];
        
        for (let j = 1; j < strs.length; j++) {
            const str = strs[j];
            
            if (str[i] !== char) {
                return prefix;
            }

        }
        
        prefix += char;
    }
    
    return prefix
};


/*
Input: strs = ["flower","flow","flight"]
Output: "fl"

Input: strs = ["dog","racecar","car"]
Output: ""
Explanation: There is no common prefix among the input strings.
*/