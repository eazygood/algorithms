// Words=[aabbcc, aakkff, akkffkk, tjjiijj, deftg]. word="mnnssnn". Output=[akkffkk, tjjiijj]

const words = ['aabbcc', 'aakkff', 'akkffkk', 'tjjiijj', 'deftg'];
const word = 'mnnssnn';
const output = ['akkffkk', 'tjjiijj'];

const checker = (words, word) => {
	const map = {};
	const res = [];

	const resWord = {};
	resWord[word] = {};

	for (const letters of word) {
		resWord[word][letters] = (resWord[word][letters] + 1) || 1;
	}


	for (const w of words) {
		if (word === w) {
			res.push(w);
			continue;
		}

		if (word.length !== w.length) {
			continue;
		}


		if (map[w]) {
			continue;
		}

		map[w] = {}

		for (const letters of w) {
			map[w][letters] = (map[w][letters] + 1) || 1;
		}
	}


	const searchable = Object.values(Object.values(resWord)[0]);
	for (let k in map) {
		let nums = Object.values(map[k])
		let flag = false;
		for (let i = 0; i < nums.length; i++) {
			if (nums[i] !== searchable[i]) {
				flag = false;
			} else {
				flag = true;
			}
		}

		if (flag) {
			res.push(k);
		}

	}

	console.log(res);

	return res;
}

function similarWords(words, word) {
	const getPattern = (word) => {
		let pattern = '';
		const charMap = new Map();
		let currentChar = 'a';

		for (let char of word) {
			if (!charMap.has(char)) {
				charMap.set(char, currentChar);
				currentChar = String.fromCharCode(currentChar.charCodeAt(0) + 1);
			}

			pattern += charMap.get(char);
		}

		return pattern;
	}

	const wordPattern = getPattern(word);

	console.log(wordPattern)
	const result = [];
	for (const w of words) {
		if (getPattern(w) === wordPattern) {
			result.push(w)
		}
	}

	console.log(result);
	return result;
}

similarWords(words,word);
