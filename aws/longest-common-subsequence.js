/**
 * @param {string} text1
 * @param {string} text2
 * @return {number}
 */
 const longestCommonSubsequence = function(text1, text2) {
    const m = text1.length;
    const n = text2.length;
    
    const t1 = (new Array(m+1)).fill(0).map(_ => (new Array(n+1)).fill(0))
    
   for (let i = 0; i <= m;i++) {
        for (let j = 0; j <= n;j++) {
            
            if (i === 0 || j ===0) {
                t1[i][j] = 0
            } else if (text1[i-1] === text2[j-1]) {
                t1[i][j] = t1[i-1][j-1] + 1
            } else {
                t1[i][j] = Math.max(t1[i-1][j], t1[i][j-1])
            }
        }    
   }
        
    return t1[m][n]
};

/*
Input: text1 = "abcde", text2 = "ace" 
Output: 3  
Explanation: The longest common subsequence is "ace" and its length is 3.

Input: text1 = "abc", text2 = "abc"
Output: 3
Explanation: The longest common subsequence is "abc" and its length is 3.

Input: text1 = "abc", text2 = "def"
Output: 0
Explanation: There is no such common subsequence, so the result is 0.
*/