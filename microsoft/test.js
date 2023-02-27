
// you can write to stdout for debugging purposes, e.g.
//  ["rp", "ph", "ur", "sm", "mu"]

// const input = ['rp', 'ph', 'ur', 'sm', 'mu'];
// const input = ['sm', 'rp', 'ph', 'ur', 'mu'];
const input = ['ar', 'ka', 'ra', 'at', 'te'];
// const input = ['pa', 'ap', 'ag', 'go', 'oi'];

const composeWord = (input) => {
	let res = [];
	let tmpRes = [];
	const init = input[0];

	const iterable = (input, val) => {
		if (!val) {
			return;
		}

		if (input.length === 1) {
			tmpRes.push(val);
			return;
		}

		if (input.length < 2) {
			return;
		}

		const chunk = val.split('');
		let found1 = false;
		let found2 = false;

		for (let i = 0; i < input.length; i++) {
			const tmp = input[i].split('');

			if (chunk[0] === tmp[1]) {
				found1 = true;
			}

			if (chunk[1] === tmp[0]) {
				found2 = true;
			}
		}

		if (!found1 && found2) {
			tmpRes.push(val);
			const index = input.indexOf(val);
			input.splice(index, 1);
			iterable(input, input[0]);
		} else {
			const element = input.shift();
			input.push(element);

			iterable(input, input[0]);
		}
	}


	iterable(input, init);

	// for (let i = 0; i < input.length; i++) {
	// 	if (!res.includes(input[i])) {
	// 		res.unshift(input[i]);
	// 	}
	// }


	console.log(tmpRes);

	const lastItem = tmpRes.pop();

	const result = tmpRes.map(ch => ch.split('')[0]).concat(lastItem).join('');
	console.log(result);
	
	return res;
};

const result = 'smurph';

composeWord(input);