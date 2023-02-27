/**
 * @param {number[]} nums
 * @return {number}
 */
var findShortestSubArray = function(nums) {
    // let maxFreq = 0;
    // let freq = {};
    // let first = {};
    // let shortestSubArr = 1;

    // for (let i = 0; i < nums.length; i++) {
    //     const num = nums[i];

    //     if (freq[num]) {
    //         freq[num]++;
    //     } else {
    //         freq[num] = 1
    //         first[num] = i;
    //     }

    //     if (freq[num] > maxFreq) {
    //         maxFreq = freq[num];
    //         shortestSubArr = i - first[num] + 1;
    //     }

    //     if (freq[num] === maxFreq) {
    //         shortestSubArr = Math.min(shortestSubArr, i - first[num] + 1);
    //     }
    // }
    let degree = 0;
    const numCounts = {}

    let minLen = 0;
    const firstSeen = {};

    for (let i = 0; i < nums.length; i++) {
        const num = nums[i];
        if (numCounts[num]) {
            numCounts[num]++;
        } else {
            numCounts[num] = 1;
            firstSeen[num] = i
        }

        if (numCounts[num] > degree) {
            degree = numCounts[num];
            minLen = i - firstSeen[num] + 1;
        } else if (numCounts[num] === degree) {
            minLen = Math.min(minLen, i - firstSeen[num] + 1);
        }
    }

    // return shortestSubArr;
    return minLen;
};