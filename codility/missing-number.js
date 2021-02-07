// const A = [-2,-3,1, 3, 6, 4, 1, 2];
const A = [-1, -3];
function solution(A) {
    // write your code in JavaScript (Node.js 8.9.4)
    if (A.length < 1) {
        return 0;
    }


	const filteredNums = (nums) => nums.sort().reduce((acc, num) => {
		if (num > 0 && !acc.includes(num)) {
			 acc.push(num);
			 return acc;
		}

		return acc;
	}, [])

	const filtered = filteredNums(A);

	if (filtered.length  < 1) {
		return 1;
	}

	const missingNumbers = [];
	let missing = 0;

    filteredNums(A).forEach(num => {
		missing++;
		if (missing !== num) {
			missingNumbers.push(missing)
		}
	});

	if (missingNumbers.length > 0) {
		return missingNumbers[0]
	}

	return A[A.length - 1] + 1;
}


function solution2(A) {
	A.sort((a, b) => a - b);
    return A.reduce((acc, val) => acc === val ? acc + 1 : acc, 1);
}