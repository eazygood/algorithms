/**
 * @param {string} s
 * @return {string[]}
 */
var letterCasePermutation = function(s) {
	let n = s.length;
	let res = [];
	let char = /[a-zA-Z]/;
	let arr = [];
 
	const bactracking = (i) => {
		if (i === n) {
			res.push(arr.join(''));
			return
		}
 
		if (char.test(s[i])) {
			arr[i] = s[i].toLowerCase();
			bactracking(i+1);
			arr[i] = s[i].toUpperCase();
			bactracking(i+1);
		} else {
		 arr[i] = s[i];
		 bactracking(i+1);
		}
 
	}
 
	bactracking(0);
 
	return res;
 
 };