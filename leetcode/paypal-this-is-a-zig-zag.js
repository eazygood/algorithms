/*
Given a string and a number of lines k, print the string in zigzag form. In zigzag, characters are printed out diagonally from top left to bottom right until reaching the kth line, then back up to top right, and so on.
For example, given the sentence "thisisazigzag" and k = 4, you should print:
t     a     g
 h   s z   a
  i i   i z
   s     g

*/
/**
 * @param {string} s
 * @param {number} numRows
 * @return {string}
 */
 const convert = function(s, numRows) {
    const arr = [];
    
    for (let i = 0; i < numRows; i++) {
        arr.push([])
    }
    
    let i = 0;
    let flag = true;
    
    for (let char of s) {
        arr[i].push(char)
        if (numRows > 1) {
            if (flag) {
                i += 1;
                if (i === numRows - 1) {
                    flag = false;
                }
            } else {
                i -= 1;
                if (i === 0) {
                    flag = true;
                }
            }
        }
    }
    
    let res = '';
    
    for (let j = 0; j < numRows; j++) {
        res += arr[j].join('')
    }
    return res;
};
}