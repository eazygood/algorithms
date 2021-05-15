/**
 * @param {string} s
 * @return {string}
 */
const reverseWords = function (s) {
	const a = s.trim().split(' ').filter(word => word.length > 0).reverse().join(' ');
	// const a = s.trim().split(' ')
	console.log(a);
};

const reverseWords2 = function (s) {
	const arr = s.trim().split(' ');
	let arrIndexSpace;

	while ((arrIndexSpace = arr.indexOf('')) > -1) {
		arr.splice(arrIndexSpace, 1);
	}
	

	let i = 0
	let j = arr.length - 1
	for (i = 0; i < (arr.length / 2); i++, j--) {
		const tmp = arr[i]
		arr[i] = arr[j]
		arr[j] = tmp
	}

	return arr.join(' ');
};


// const words = 'he sky is blue';
const words = 'a good   example';

reverseWords2(words)