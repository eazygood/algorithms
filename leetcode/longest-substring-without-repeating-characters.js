let s = 'abcabcbb';
s = 'pwwkew';

const lengthOfLongestSubstring = (s) => {
	if (s.length === 0) {
		return 0;
	}

	const splitted = s.split('');
	const chars = [];
	const sequences = [];

	let i = 0;
	let next = 1;
	let lastCheckedLetter = splitted[0];

	while (i < splitted.length) {
	}
}


lengthOfLongestSubstring(s);