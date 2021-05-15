/**
 * Fastest version than with Set
 * Complexity O(n), Memory O(n)
 * @param {number[][]} logs
 * @param {number} k
 * @return {number[]}
 */
 const findingUsersActiveMinutes = function(logs, k) {
    const map = new Map();
    const ans = (new Array(k)).fill(0);
    
    for (let i = 0; i < logs.length; i++) {
        const [id, um] = logs[i];
        
        if (!map.has(id)) {
            const umArr = [];
            umArr.push(um)

            map.set(id, umArr);
            
            continue;
        }
        
        const umArr = map.get(id);
        umArr.push(um)
        
        map.set(id, umArr);
    }
    
    
    map.forEach((el) => {
        const unique = [...new Set(el)]
        let len = unique.length;
        
        if (len <= k) {
            ans[len-1]++
        }
    })
    
    return ans
};

/*
Input: logs = [[0,5],[1,2],[0,2],[0,5],[1,3]], k = 5
Output: [0,2,0,0,0]
*/