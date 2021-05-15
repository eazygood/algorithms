/**
 * @param {number} n
 * @return {number}
 */
const numberOfMatches = function (n) {
	let res = 0;

	const traverse = (n) =>{
		let matches = 0;
		let team = 0
		if (n % 2 === 0) {
			matches = n / 2;
			team = n / 2
		} else {
			matches = (n - 1) / 2;
			team = (n - 1) / 2 + 1;
		}
	
		res += matches;
	
		if (team <= 1) {
			return;
		}
	
		traverse(team)
	}

	traverse(n)


	return res;
};


const numberOfMatches2 = function (n) {
	let matches = 0;
	let teams = n;

	while (teams > 1) {
		matches += teams % 2 ? (teams - 1) / 2 : teams / 2
		teams = teams % 2 ? (teams -1) / 2 + 1 : teams / 2 
	}
	return matches;
};



numberOfMatches2(14)