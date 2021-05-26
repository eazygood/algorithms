const minCountToPalindrome = (s) => {
	const str = s.split('');
	const n = str.length;
	
	let count = 0;

	for (let i = 0; i < n / 2; i++) {
		let left = i;
		let right = n - left -1 ;	

		while (left < right) {
			if (str[left] === str[right]) {
				break;
			}

			right--
		}

		

		if (left === right) {
			return -1;
		}

		for (let j = right; j < n - left-1 ; j++) {
			let ch = str[j];
			str[j] = str[j+1];
			str[j+1] = ch;
			count++
		}

	}


	return count;
}

let str = 'ntiin';
str = 'aabb';
str = 'mamad';

console.log(minCountToPalindrome(str));