
const runRecursively = (nums, k, startIndex, endIndex, res) => {
	let sum = 0;
	let sum2 = 0;
	const len = nums.length;
	for (let i = startIndex; i < len; i++) {
		sum = sum + nums[i]
	}

	for (let j = len-endIndex; j > 0; j--) {
		sum2 = sum2 + nums[j]
	}

	if (sum === k) {
		res++
	}

	if (sum2 === k) {
		res++
	}

	if (len !== startIndex) {
		startIndex =  startIndex + 1;
		endIndex = endIndex + 1;
		return runRecursively(nums, k, startIndex, endIndex, res)
	}

	return res;
}
const subarraySum = function(nums, k) {

	// fast O(n)
	const map = new Map();
	let res = 0;
	let sum = 0;
	map.set(0, 1);
	for (let i = 0; i < nums.length; i++) {
		sum += nums[i]

		if (map.has(sum - k)) {
			res += map.get(sum-k);
		}

		map.set(sum, map.has(sum) ? map.get(sum) + 1 : 1)
	}

	// slow bruteforce O(n)
	let res2 = 0;
	for (let i = 0; i < nums.length; i++) {
		let sum = 0;

		for (let j = i; j < nums.length; j++) {
			sum += nums[j];

			if (sum === k) {
				res2++;
			}
		}
	}

};



// const nums = [1,1,1];
// const k = 2
// const nums = [1,2,3];
// const k = 3
const nums = [10, 2, -2, -20, 10];
const k = -10

subarraySum(nums, k);