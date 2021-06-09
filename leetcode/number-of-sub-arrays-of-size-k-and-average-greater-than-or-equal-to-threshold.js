/**
 * @param {number[]} arr
 * @param {number} k
 * @param {number} threshold
 * @return {number}
 */
 const numOfSubarrays2 = function(arr, k, threshold) {
    const n = arr.length;
    let res = 0;
    let subArrSum = 0;
    
    for (let i = 0; i < n; i++) {
        if (i < k) {
            subArrSum += arr[i];
            
        } else {
            if (subArrSum / k >= threshold) {
                res++;
            }

            subArrSum = subArrSum - arr[i - k];
            subArrSum = subArrSum + arr[i];
        }
    }
    
    if (subArrSum / k >= threshold) {
        res++;
    } 
    
    
    return res;
};


const numOfSubarrays = function(arr, k, threshold) {
    if (arr.length < 1) {
		return 0
	}
    
    let sum = 0
    let count = 0
    let product = k * threshold
    
    for (let i = 0; i< arr.length; i++) {
        let val = arr[i];
        
        sum += val
        if (i >= k - 1) {
            if (sum >= product) {
                count++
            }
            
            sum -= arr[i - k + 1]
        }
    }    
    return count
};


/*
Input: arr = [2,2,2,2,5,5,5,8], k = 3, threshold = 4
Output: 3
Explanation: Sub-arrays [2,5,5],[5,5,5] and [5,5,8] have averages 4, 5 and 6 respectively. All other sub-arrays of size 3 have averages less than 4 (the threshold).
*/