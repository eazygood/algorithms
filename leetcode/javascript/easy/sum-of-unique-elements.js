/**
 * @param {number[]} nums
 * @return {number}
 */
const sumOfUnique = function(nums) {
    const map = {}
    let count = 0;

    for (let num of nums) {
       map[num] = map[num] + 1 || 1

       if (map[num] === 1) {
           count += num;
       } else if (map[num] === 2) {
           count -= num;
       }
    }

    return count;
};

const sumOfUnique2 = function(nums) {
    const map = {}
    let count = 0;

    for (let num of nums) {
       map[num] = map[num] + 1 || 1
    }

    for(let n in map) {
        if (map[n] > 1) {
            continue;
        }
        count += Number(n);
    }

    return count;
};