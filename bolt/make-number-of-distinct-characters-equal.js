/**
 * @param {string} word1
 * @param {string} word2
 * @return {boolean}
 */
const ord = (c) => c.charCodeAt();
const swap = (a,b, i, j) => {
	a[i]--;
	b[i]++;
	a[j]++;
	b[j]--;
}
const isEqualDistinct = (a,b) => {
	let cntA = 0;
	let cntB = 0;

	for (let i = 0; i < 26; i++) {
		if (a[i] > 0) {
			cntA++;
		}

		if (b[i] > 0) {
			cntB++;
		}
	}

	return cntA === cntB;
}

const isItPossible = function(word1, word2) {
   let occ1 = findOccurance(word1);
   let occ2 = findOccurance(word2);

   for (let i = 0; i < 26; i++) {
	   if (occ1[i] > 0) {
		   for (let j = 0; j < 26;j++) {
			   if (occ2[j] > 0) {
				   swap(occ1,occ2, i, j);
				   if (isEqualDistinct(occ1,occ2)) {
					   return true;
				   }
				   swap(occ1, occ2,j, i);
			   }
		   }

	   }
   }

   return false;
};

//brute force
const isItPossible2 = function(word1, word2) {
    const CHARS = 26; // 26 english letters
    // const distinct = ['a', 'b', 'c', 'd', 'e']
	word1 = [...new Set(word1)].join('');
	word2 = [...new Set(word2)].join('');

	const swap = (str1, str2, i, j) => {
		// console.log('before', str1, str2, i , j);
		const arr1 = str1.split('');
		const arr2 = str2.split('');

		// console.log(arr1, arr2);

		// [arr1[i], arr2[j]] = [arr1[j], arr1[i]]
		
		const tmp = arr1[i];

		if (arr1[i]) {
			if (arr2[j]) {
				arr1[i] = arr2[j];
			}
		}

		if (arr2[j]) {
			if (tmp) {
				arr2[j] = tmp;
			}
		}

		str1 = arr1.join('')
		str2 = arr2.join('')
		console.log('after', str1, str2);

		return {str1, str2};
	}


	for (let i = 0; i < word1.length; i++) {
		for (let j = 0; j < word2.length; j++) {
			if (word1[i] === word2[j]) {
				continue;
			}


			const a = word1;
			const b = word2;
			// console.log(a, b);
			const { str1, str2} = swap(a, b, i, j)
			// console.log(str1, str2)
			// console.log(word1, word2)

			const dNumWord1 = [...new Set(str1)].length
			const dNumWord2 = [...new Set(str2)].length

			if (dNumWord1 === dNumWord2) {
				return true;
			}

			[word1[j], word2[i]] = [word1[i], word1[j]];
		}
	}


	return false;

	
};


const word1 = "fjeiacgomcjkigghmjkdjqfgnjahkfggbbqamqgeaipofkfojpmgkqmjachqqbaflfkckjklajebqeakmlf";
const word2 = "kndkhlfknldhhfabeecmndlikgcglecjnlceglnkcggkhhclhelflgefmel";

console.log(isItPossible(word1, word2));