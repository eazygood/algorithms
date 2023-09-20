/**
 * @param {number[]} nums
 * @param {number} k
 * @return {number}
 */
var subarraysDivByK = function(nums, k) {
    const prevsums = Array(k).fill(0);
    const mod = (n, m)=> (n % m + m) % m;
    let ans = 0, prev = 0;
    for(const num of nums){
        prev = mod(prev + num, k)
        if(prev == 0) ans++;
        ans+=prevsums[prev];
        prevsums[prev]++;
    }
    return ans;
};

// func subarraysDivByK(nums []int, k int) int {
//     remCount := make([]int, k)
//     remCount[0] = 1
//     numSubarry, prefixSum := 0, 0
//     for i := range nums {
//         prefixSum += nums[i]
//         rem := prefixSum % k
//         if rem < 0 {
//             rem += k
//         }
//         numSubarry += remCount[rem]
//         remCount[rem]++
//     }
//     return numSubarry
// }