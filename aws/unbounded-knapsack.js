const assert = require('assert')
const knapsack = (values, weights, W) => {
	const m = values.length;
	// const n = values.length;

	const t = Array(m+1).fill(0);

	for (let i = 0; i <= m; i++) {
		t[i] = Array(m+1);
		for (let w = 0; w <= W; w++) {
			console.log(i, w)
			if (i === 0 || w === 0) {
				t[i][w] = 0;
				console.log('tut');
			} else if (weights[i-1] <= w) {
				console.log('tut', Math.max(values[i-1] + t[i-1][w - weights[i-1]], t[i-1][w]));
				t[i][w] = Math.max(values[i-1] + t[i-1][w - weights[i-1]], t[i-1][w]);
			} else {
				t[i][w] = t[i - 1][w];
			}
		}
	}

	return t[m][W];
}

/*
Input:
values = [60,100,120]
weigth = [10, 20, 30]
W = 50
*/

assert.equal(220, knapsack([60,100,120], [10, 20, 30], 50));