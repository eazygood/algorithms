// const A = [4, -1, 0, 3];
// const B = [-2, 6, 0, 4];

// const A = [0, 4, -1, 0, 3];
// const B = [0, -2, 5, 0, 3];

const A = [2, -2, -3, 3]
const B = [0, 0, 4, -4]

// const A = [3,2,6];
// const B = [4,1,6];

function solution(A, B) {
	const findSplitPoint = (arr) => {
		const fairInx = [];

		let leftSum = arr[0];
		let rightSum = 0

		for (let i = 0; i < arr.length; i++) {
			let index = i + 1;
			let leftSide = arr.slice(0, index);
			let rightSide = arr.slice(index, arr.length);

			leftSum = leftSide.reduce((a, b) => a + b);
			rightSum = rightSide.length === 0 ? 0 : rightSide.reduce((a, b) => a + b);

			if (rightSide.length < 1) {
				return fairInx
			}

			if (leftSum === rightSum) {
				fairInx.push(JSON.stringify({
					inx: index,
					sum: leftSum
				}))
			}
		}

		return fairInx
	}

	const fairA = findSplitPoint(A)
	const fairB = findSplitPoint(B);

	const countFairIndexes = (arr1, arr2, counter) => {
		arr1.forEach(el => {
			if (arr2.includes(el)) {
				counter++;
			}
		});

		return counter
	}

	if (fairA.length >= fairB) {
		return countFairIndexes(fairA, fairB, 0)
	}

	return countFairIndexes(fairA, fairB, 0)
}


console.log(solution(A, B));
