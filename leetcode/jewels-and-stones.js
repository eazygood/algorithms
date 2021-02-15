/*
You're given strings jewels representing the types of stones that are jewels, 
and stones representing the stones you have. Each character in stones is a type of stone you have. 
You want to know how many of the stones you have are also jewels.

Letters are case sensitive, so "a" is considered a different type of stone from "A".

Input: jewels = "aA", stones = "aAAbbbb"
Output: 3

Input: jewels = "z", stones = "ZZ"
Output: 0
*/

let jewels = "aA", stones = "aAAbbbb"
jewels = "z", stones = "ZZ"

/**
 * @param {string} jewels
 * @param {string} stones
 * @return {number}
 */
const numJewelsInStones = (jewels, stones) => {
    const jews = jewels.split('');

	let output = 0;
	stones.split('').forEach(el => {
		if (jews.includes(el)) {
			output++;
		}
	});

	return output
};

numJewelsInStones(jewels, stones)

