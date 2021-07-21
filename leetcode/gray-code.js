/**
 * @param {number} n
 * @return {number[]}
 */
 const grayCode = function(n) {
    // Space: O (2 ^ n)
    const result = [0]
    
    // Time: O (n ^ 2)
    for (let i = 1; i <= n; i++) {
        result.push(...result.slice(0).reverse().map(item => item + 2 ** (i - 1)));
    }
    
    return result
};

/*

Input: n = 2
Output: [0,1,3,2]
Explanation:
The binary representation of [0,1,3,2] is [00,01,11,10].
- 00 and 01 differ by one bit
- 01 and 11 differ by one bit
- 11 and 10 differ by one bit
- 10 and 00 differ by one bit
[0,2,3,1] is also a valid gray code sequence, whose binary representation is [00,10,11,01].
- 00 and 10 differ by one bit
- 10 and 11 differ by one bit
- 11 and 01 differ by one bit
- 01 and 00 differ by one bit
*/