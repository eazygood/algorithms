/**
 * @param {string[]} words
 * @return {string[]}
 */
const commonChars = function (words) {
	const res = [];

	const firstWordArr = [...words[0]];

	for (const ch of firstWordArr) {
		if (words.every(word => word.includes(ch))) {
			res.push(ch);
			words = words.map(word => word.replace(ch, ''));
		}
	}


	return res;

	// }
};


/*
Input: ["bella","label","roller"]
Output: ["e","l","l"]
*/

const test = ["bella","label","roller"];
commonChars(test);