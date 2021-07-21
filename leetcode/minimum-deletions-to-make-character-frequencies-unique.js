/**
 * @param {string} s
 * @return {number}
 */
 const minDeletions2 = function(s) {
    let freqMap = new Map();
    
    for (const char of s) {
        if (!freqMap.has(char)) {
            freqMap.set(char, 1);
            continue;
        }
        
        freqMap.set(char, freqMap.get(char) + 1);
    }
    
    
    freqMap = new Map([...freqMap.entries()].sort((a, b) => b[1] - a[1]))
    
    let res = 0;
    let f = freqMap.entries().next().value[1];
    
    freqMap.forEach((freq, char) => {
        if (freq > f) {
            
            if (f > 0) {
                res += Math.abs(f - freq)
            } else {
                res += freq
            }
        }
        
        f = Math.min(f-1,freq - 1)
    })
    
    return res;
};

const minDeletions = function(s) {
    let freqMap = new Map();
    
    for (const char of s) {
        if (!freqMap.has(char)) {
            freqMap.set(char, 1);
            continue;
        }
        
        freqMap.set(char, freqMap.get(char) + 1);
    }
    
    
    let res = 0;
    const seen = [];
    freqMap.forEach((freq, char) => {
        while(seen.includes(freq)) {
            if (freq === 0) {
                break;
            }
            
            freq -= 1
            res++;
        }
        seen.push(freq)
    });
    
    return res;
};

/*
Input: s = "aaabbbcc"
Output: 2
Explanation: You can delete two 'b's resulting in the good string "aaabcc".
Another way it to delete one 'b' and one 'c' resulting in the good string "aaabbc".

Input: s = "abcdefghijklmnopqrstuvwxwzabcdefghijklmnopqrstuvwxwzabcdefghijklmnopqrstuvwxwzabcdefghijk"
Output: 73
*/