/**
 * @param {number} numRows
 * @return {number[][]}
 */
 const generate = function(numRows) {
    const arr = [];
    
    if (numRows < 2) {
        return [[1]];
    }
    
    arr.push([1]);
    
    for (let i = 0; i < numRows-1; i++) {
        let tmp = [];
        
        for (let j = 0; j < arr[i].length; j++) {
            let next = arr[i][j + 1] || null;
            let prev = arr[i][j - 1] || null;
            let cur = arr[i][j];
            
            if (!prev && !next) {
                tmp = [...tmp, 1, 1]
                continue;
            }
        
            if (!prev) {
               tmp.push(1);
               continue;
            }
            
            if (prev && next) {
                tmp = [...tmp, prev+cur]
                continue;
            }
            
            
            if (!next) {
                tmp = [...tmp, prev+cur, 1]
            }
        }
        
        arr.push(tmp);
        tmp = [];
    }
    
    return arr;
};

// faster
const generate = (numRows) => {
    let res = [[1]];
    
    for (let prev = 0, i = 0; --numRows; i = 0, prev++) {
        res.push([1])
        
        while(i < res[prev].length - 1) {
            res[prev+1].push(res[prev][i] + res[prev][++i])
        }
        
        res[prev+1].push(1);
    }
    
    return res;
}

/*
Input: numRows = 5
Output: [[1],[1,1],[1,2,1],[1,3,3,1],[1,4,6,4,1]]
*/

