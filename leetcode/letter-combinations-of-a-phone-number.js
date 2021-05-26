/**
 * @param {string} digits
 * @return {string[]}
 */
const letterCombinations = function(digits) {
    const combinations = new Map();
    combinations.set('1', []);
    combinations.set('2', ['a', 'b', 'c']);
    combinations.set('3', ['e', 'd', 'f']);
    combinations.set('4', ['g', 'h', 'i']);
    combinations.set('5', ['j', 'k', 'l']);
    combinations.set('6', ['m', 'n', 'o']);
    combinations.set('7', ['p', 'q', 'r', 's']);
    combinations.set('8', ['t', 'u', 'v']);
    combinations.set('9', ['w', 'x', 'y', 'z']);
    combinations.set('0', []);
    
    let result = [];
    for (const digit of digits) {
        const combi = combinations.get(digit);
        
        if (result.length < 1) {
            result.push(combi);
            continue;
        }
        
        let tmp1 = result.pop();
        let combiArr = [];
        
        for (let i = 0; i < combi.length; i++) {
            let combiLetter = combi[i];
            
            for (let j = 0; j < tmp1.length; j++) {
                combiArr.push(tmp1[j] + combiLetter);
            }
        }
        
        result.push(combiArr);
    }
    
    if (result.length < 1) {
        return [];
    }
    
    
    return result.pop().sort();
};


const letterCombinations1 = (digits) => {
	if (digits === "") {
		return [];
	}

	const CHARS = {2: "abc", 3:"def", 4:"ghi", 5:"jkl",6:"mno",7:"pqrs",8:"tuv",9:"wxyz"};

	let queue = [''];
	let depth = 0;

	while(queue.length > 0 && depth < digits.length) {
		let level = queue.length;
		let letter = CHARS[digits[depth]];

		for (let i = 0; i < level; i++) {
			let current = queue.shift();
			for (let j = 0; j < letter.length; j++) {
				queue.push(current + letter[j]);
			}
		}

		depth++;
	}

	return queue;
}

/*
	Input: digits = "23"
	Output: ["ad","ae","af","bd","be","bf","cd","ce","cf"]
*/