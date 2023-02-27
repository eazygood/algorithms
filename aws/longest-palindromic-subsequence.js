const assert = require('assert')
/*
Input: s = "bbbab"
Output: 4
Explanation: One possible longest palindromic subsequence is "bbbb".

Input: s = "cbbd"
Output: 2
Explanation: One possible longest palindromic subsequence is "bb".
*/

/**
 * @param {string} s
 * @return {number}
 */
var longestPalindromeSubseq = function (s) {
	const n = s.length;
	const t = Array(n + 1).fill(0).map(_ => Array(n + 1).fill(0));


	for (let i = n - 1; i >= 0; i--) {
		for (let j = i; j < n; j++) {
			if (s[i] === s[j]) {
				if (j - i <= 1) {
					t[i][j] = j - i + 1;
				} else {
					t[i][j] = t[i + 1][j - 1] + 2
				}
			} else {
				t[i][j] = Math.max(t[i + 1][j], t[i][j - 1])
			}
		}
	}

	return t[0][n - 1]
};

// assert.equal(4, longestPalindromeSubseq('bbbab'));
// assert.equal(2, longestPalindromeSubseq('cbbd'));
assert.equal(2, longestPalindromeSubseq('aabaa'));
// assert.equal(4, longestCommonSubstring('abcdxyz', 'xyzabcd'));
// assert.equal(6, longestCommonSubstring('zxabcdezy', 'yzabcdezx'));