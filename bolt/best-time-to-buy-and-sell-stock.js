/**
 * @param {number[]} prices
 * @return {number}
 * O(n) time
 * O(1) space
 */
const maxProfit = function(prices) {
    if (prices.length < 1) {
		return 0;
	}

	let maxProfit = 0;
	let left = 0;
	let right = 1;

	while (right < prices.length) {
		if (prices[left] < prices[right]) {

			let profit = prices[right] - prices[left];

			maxProfit = Math.max(maxProfit, profit);
		} else {
			left = right;
		}

		right++;

	}

	return maxProfit;
};

const maxProfit2 = function(prices) {
    if (prices.length < 1) {
		return 0;
	}

	let maxProfit = 0;
	let left = 0;
	let right = 1;

	while (left < right) {
		if (right > prices.length) {
			return maxProfit;
		}

		let profit = prices[right] - prices[left];

		maxProfit = Math.max(maxProfit, profit);

		if (prices[left] > prices[right]) {
			left = right;
			right++;
		} else {
			right++;
		}
	}

	return maxProfit;
};