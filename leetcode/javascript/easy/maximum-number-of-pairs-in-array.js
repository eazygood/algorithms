/**
 * @param {number[]} nums
 * @return {number[]}
 */
const numberOfPairs = function(nums) {
    const set = new Set();
    let pairs = 0;

    for (let num of nums) {
        if (set.has(num)) {
            set.delete(num);
            pairs++;
        } else {
            set.add(num);
        }
    }

    return [pairs, set.size]
}

const numberOfPairs2 = function(nums) {
    if (nums.length < 1) {
        return [0, 0]
    }

    let pairs = 0;
    let leftOvers = 0;

    const map = {};

    for (let num of nums) {
        map[num] = map[num] + 1 || 1;

        if (map[num] === 2) {
            map[num] = 0;
            pairs++;
        }
    }

    for (let n in map) {
        if (map[n] !== 0) {
            leftOvers++
        }
    }


    return [pairs, leftOvers];
};
