/**
 * @param {number[]} nums
 * @return {number[][]}
 */
const permute = function(nums) {
    const res = [];
    
    const permuteHelper = (arr, index) => {
        if (index === arr.length) {
            res.push([...arr]);
        } else {
            for (let i = index;i < arr.length; i++) {
                [arr[index], arr[i]] = [arr[i], arr[index]];
                permuteHelper(arr, index+1);
                [arr[index], arr[i]] = [arr[i], arr[index]];
            }
        }
    }

    permuteHelper(nums, 0);

    return res
};