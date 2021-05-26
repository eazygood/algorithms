/**
 * O(n)
 * @param {number[]} arr
 * @return {number}
 */
 const sumOddLengthSubarrays = function(arr) {
	let count = 0;
    let n = arr.length;
    for (let i = 0; i < n; i++) {
        for (let j = i; j < n; j++) {
            if ((i - j) % 2 === 0) {
                for (let k = i; k <= j; k++) {
                    count += arr[k]
                }
            }            
        }
    }
    
    return count;
};

// output: 58
const arr = [1,4,2,5,3]

sumOddLengthSubarrays(arr);