let s = 'abcabcbb'; // abc
s = 'bbbbb' // b
s = 'pwwkew'; // wke
s = 'dvdf'; // wke


// Given a string s, find the length of the longest substring without repeating characters.
const lengthOfLongestSubstring = (s) => {
	if (s.length === 0) {
		return 0;
	}

	let maxLen = 0;
	let current = new Set;

	for (const character of s) {
		if (current.has(character)) {
			const substr = [...current];

			maxLen = Math.max(maxLen, substr.length);
			current = new Set(substr.slice(substr.indexOf(character) + 1))
		}

		current.add(character);
	}

	return Math.max(maxLen, current.size)
}


lengthOfLongestSubstring(s);