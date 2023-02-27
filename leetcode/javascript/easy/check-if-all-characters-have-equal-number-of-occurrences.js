/**
 * @param {string} s
 * @return {boolean}
 */

const areOccurrencesEqual = function(s) {
    let map = {};

	for (let i of s) {
		map[i] = map[i] + 1 || 1;
	}

	let arr = new Set(Object.values(map));

	return arr.size === 1;
};

const areOccurrencesEqual2 = function(s) {
    const chars = s.split('');
    const memo = {};

    for (let char of chars) {
        if (!memo[char]) {
            memo[char] = 0;
        }

        memo[char]++;
    }

    let prevNum;

    for (let m in memo) {
        if (!prevNum) {
            prevNum = memo[m];
            continue;
        }

        if (prevNum !== memo[m]) {
            return false
        }

        prevNum = memo[m];
    }


    return true;
};