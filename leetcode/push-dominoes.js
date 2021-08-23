/**
 * @param {string} dominoes
 * @return {string}
 */
 const pushDominoes = function(dominoes) {
    if (dominoes.length < 1) {
        return [];
    }
    
    const n = dominoes.length;
    
    const left = new Array(n);
    let nearestLeftIndex = -1;
    
    for (let i = n-1; i >= 0; i--) {
        let char = dominoes[i];
        
        if (char === 'L') {
            nearestLeftIndex = i
        } else if (char === 'R') {
            nearestLeftIndex = -1
        }
        
        left[i] = nearestLeftIndex;
    }
    
    const right = new Array(n);
    nearestLeftIndex = -1;
    
    for (let i = 0; i < n; i++) {
        let char = dominoes[i];
        
        if (char === 'R') {
            nearestLeftIndex = i
        } else if (char === 'L') {
            nearestLeftIndex = -1
        }
        
        right[i] = nearestLeftIndex;
    }
    
    const ans = new Array(n);
    for (let i = 0; i < n; i++) {
        if (dominoes[i] === '.') {
            let nearestLeft = left[i];
            let nearestRight = right[i];
            
            let leftDiff = nearestLeft === -1 ? Number.MAX_VALUE : Math.abs(nearestLeft - i);
            let rightDiff = nearestRight === -1 ? Number.MAX_VALUE : Math.abs(nearestRight - i);
            
            if (leftDiff  === rightDiff) {
                ans[i] = '.';
            } else if (leftDiff < rightDiff) {
                ans[i] = 'L';
            } else if (leftDiff > rightDiff) {
                ans[i] = 'R';
            }
        } else {
            ans[i] = dominoes[i]
        }
    }
    
    // console.log(left, right, ans);
    
    return ans.join('');
};


/*
Input: dominoes = "RR.L"
Output: "RR.L"
Explanation: The first domino expends no additional force on the second domino.

Input: dominoes = ".L.R...LR..L.."
Output: "LL.RR.LLRRLL.."
*/