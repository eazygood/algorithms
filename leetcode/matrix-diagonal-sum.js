/**
 * @param {number[][]} mat
 * @return {number}
 */
const diagonalSum = function (mat) {
	const res = 0;

	let left = 0
	let right = mat[0].length - 1;

	for (let i = 0; i < mat.length; i++) {
		let fromLeft = mat[i][left];
		let fromRight = mat[i][right];

		if (left === right) {
			res += fromLeft;
		} else {
			res += (fromLeft + fromRight)

		}

		left++
		right--
	}

	return res
};

const diagonalSum2 = function (mat) {
	let res = 0;
	let middle = Math.floor(mat.length / 2);

	for (let i = 0; i < mat.length; i++) {
		res += mat[i][i];
		res += mat[i][mat.length - 1 - i];
	}

	res = mat.length % 2 === 0 ? res : res - mat[middle][middle];

	return res
};



// const mat = [[1, 2, 3],
// [4, 5, 6],
// [7, 8, 9]];

const mat = [[1,1,1,1],
[1,1,1,1],
[1,1,1,1],
[1,1,1,1]]

// const mat = [[5]]
diagonalSum(mat);