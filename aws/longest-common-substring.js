const assert = require('assert');
/*
Input : X = “GeeksforGeeks”, y = “GeeksQuiz” 
Output : 5 
Explanation:
The longest common substring is “Geeks” and is of length 5.

Input : X = “abcdxyz”, y = “xyzabcd” 
Output : 4 
Explanation:
The longest common substring is “abcd” and is of length 4.

Input : X = “zxabcdezy”, y = “yzabcdezx” 
Output : 6 
Explanation:
The longest common substring is “abcdez” and is of length 6
*/

const longestCommonSubstring = (text1, text2) => {
	const m = text1.length;
    const n = text2.length;
    const t1 = (new Array(m+1)).fill().map(_ => (new Array(n+1)).fill(0))

	let result = 0;

	for (let i = 0; i <= m; i++) {
		for (let j = 0; j <= n; j++) {
			if (i === 0 || j === 0) {
				t1[i][j] = 0
			} else if (text1[i-1] === text2[j-1]) {
				t1[i][j] = t1[i-1][j-1] + 1
				result = Math.max(result, t1[i][j])
			} else {
				t1[i][j] = 0;
			}
		}	
	}


	console.log(result)
	return result
}

assert.equal(5, longestCommonSubstring('GeeksforGeeks', 'GeeksQuiz'));
assert.equal(4, longestCommonSubstring('abcdxyz', 'xyzabcd'));
assert.equal(6, longestCommonSubstring('zxabcdezy', 'yzabcdezx'));