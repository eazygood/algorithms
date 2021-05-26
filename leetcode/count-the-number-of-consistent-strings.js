/**
 * @param {string} allowed
 * @param {string[]} words
 * @return {number}
 */
 const countConsistentStrings = function(allowed, words) {
    const allowedArr = allowed.split('');
    let count = 0;
    
    for (let i = 0; i < words.length; i++) {
        let str = words[i].split('');
        let notInclude = false;        
        
        for (let j = 0; j <str.length; j ++) {
            if (!allowedArr.includes(str[j])) {
                notInclude = true;
            } 
        }
        
        if (!notInclude) {
            count++;
        }
        
        notInclude = false;
        
    }
    
	console.log(count);
    return count;
};

const countConsistentStrings2 = function(allowed, words) {
	const allowedSet = new Set(allowed);

	const count = words.reduce((count, word) => {
		for (const char of word) {
			if (!allowedSet.has(char)) {
				count--;
				break;
			}
		}

		return count;
	}, words.length)

    return count;
};


let allowed = "ab", words = ["ad","bd","aaab","baa","badab"]

countConsistentStrings2(allowed, words);