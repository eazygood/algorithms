/**
 * @param {number[]} nums
 * @return {number}
 */
const removeDuplicates = function(nums) {
    if (!nums.length) {
        return 0;
    }
 
    let setArr= [...new Set(nums)];
 
    for (let i = 0; i < setArr.length; i++) {
        nums[i] = setArr[i];
    }
 
 
    
    return setArr.length;
 };
  const removeDuplicates3 = function(nums) {
    if (!nums.length) {
        return 0;
    }
 
    let curIndex = 0;
    for (let i =-1; i < nums.length-1; i++) {
        if (nums[i+1] !== nums[i]) {
            nums[curIndex] = nums[i+1];
            curIndex += 1;
        } 
    }
 
    nums.length = curIndex;
 
    return nums.length;
 };
 
 const removeDuplicates2 = function(nums) {
    if (!nums.length) {
        return 0;
    }
 
    let i = 0;
    let j = 1;
 
    while (j < nums.length) {
        if (nums[i] !== nums[j]) {
            i++;
            nums[i] = nums[j]
            j++;
        } else {
            j++
        }
    }
 
    return i + 1;
 };