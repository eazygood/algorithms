/**
 * @param {number[]} arr
 * @param {number} k
 * @param {number} x
 * @return {number[]}
 */
 const findClosestElements = function(arr, k, x) {
    let closest = []
    
    for (let i =0; i < arr.length; i++) {
        let map = {};
        map.val = arr[i]
        map.subs =  Math.abs(arr[i] - x);
        closest.push(map);
    }
    
    closest.sort((a,b) => a.subs - b.subs);
    
    return closest.slice(0, k).map(a => a.val).sort((a,b) => a - b);
};

/*
Input: arr = [1,2,3,4,5], k = 4, x = 3
Output: [1,2,3,4]

Input: arr = [1,2,3,4,5], k = 4, x = -1
Output: [1,2,3,4]
*/