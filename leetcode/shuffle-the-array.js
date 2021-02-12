/*
Given the array nums consisting of 2n elements in the form [x1,x2,...,xn,y1,y2,...,yn].

Return the array in the form [x1,y1,x2,y2,...,xn,yn].
*/

let nums = [2,5,1,3,4,7], n = 3
/**
 * @param {number[]} nums
 * @param {number} n
 * @return {number[]}
 */
const shuffle = (nums, n) => {
    const concatArr = nums.slice(n);
    return nums.slice(0, n).reduce((acc, x, i) => acc.concat([x, concatArr[i]]), [])
};

shuffle(nums, n)