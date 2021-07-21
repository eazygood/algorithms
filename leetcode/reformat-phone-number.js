/**
 * @param {string} number
 * @return {string}
 */
 const reformatNumber = function(number) {
    const clearNum = number.replace(/-/g, '').replace(/\s/g, '')
	const n = clearNum.length;

	if (n < 4) {
		return clearNum
	}

	const res = [];
	let counter = 0;
	for (let i = 0; i <= n; i++) {
		if (counter === 3) {
			res.push(clearNum.substring((i === 0 ? 0 : i - 3), i));
			counter = 0;
		}

        if (n - i < 5) {
            const difference = n - res.join('').length;
            
            if (difference === 2 || difference === 4) {
                continue;
            }    
        }

		counter++
	}

	const difference = n - res.join('').length;

	if (difference === 2) {
		const lastTwoItem = clearNum.substring(clearNum.length - 2, clearNum.length)
		res.push(lastTwoItem)
	}

	if (difference === 4) {
		const almostLastTwoItem = clearNum.substring(clearNum.length - 4, clearNum.length - 2)
		const lastTwoItem = clearNum.substring(clearNum.length - 2, clearNum.length)
		res.push(almostLastTwoItem, lastTwoItem);
	}

	return res.join('-')
};

/*
Input: number = "--17-5 229 35-39475 "
Output: "175-229-353-94-75"
*/
// const input = '--17-5 229 35-39475 ';
// const input = '123 4-5678';
const input = '1-23-45 6';

reformatNumber(input);