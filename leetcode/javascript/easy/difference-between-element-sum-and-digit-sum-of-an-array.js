/**
 * @param {number[]} nums
 * @return {number}
 */
const differenceOfSum = function(nums) {
    let sum = 0;
    let digitSum = 0;

    for (let num of nums) {
        sum += num;

        while (num > 0) {
            digitSum += num % 10;
            num = Math.floor(num / 10);
        }
    }

    return Math.abs(sum - digitSum);
}

const differenceOfSum2 = function(nums) {
    let sum = 0;
    let digitSum = 0;
    for (let num of nums) {
        sum += num
        digitSum += (num < 10 ? num : String(num).split('').reduce((a,b) => Number(a) + Number(b)))
    }

    return Math.abs(sum - digitSum);
};