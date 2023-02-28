/**
 * @param {string} s
 * @return {string}
 */
const reverseWords = function(s) {
    return s.split(' ').filter(w => w !== '').reverse().join(' ')
   
};

const reverseWords2 = function(s) {
	const ret = [];
	let word = [];

	for (let i = 0; i < s.length; i++) {
		if (s.charAt(i) === ' ') {
			//found space
			word.length > 0 && ret.unshift(word.join(''))
			// reset the current word
			word = [];
		} else {
			word.push(s.charAt(i));
		}
	}

	// if there is current word exists, add it in front
	word.length > 0 && ret.unshift(word.join(''));

	return ret.join(' ');
}