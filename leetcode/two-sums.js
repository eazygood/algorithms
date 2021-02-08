// const nums = [2,7,11,15], target = 9;
// const nums = [3,2,4], target = 6;
// const nums = [3,3], target = 6;
const nums = [2, 5, 5, 11], target = 10;

const twoSum = function (nums, target) {
	const len = nums.length;
	const sumIndx = [];

	for (let i = 0; i < len; i++) {
		for (let j = i + 1; j < len; j++) {
			if (nums[i] + nums[j] === target) {
				sumIndx.push(i, j)
				return sumIndx
			}
		}
	}

	return []
};

const twoSumMap = (nums, target) => {
	const numsLen = nums.length;
	const numsMap = new Map();

	for (let i = 0; i < numsLen; i++) {
		let diff = target - nums[i];

		if (numsMap.has(diff)) {

			return [numsMap.get(diff), i];
		} else {
			numsMap.set(nums[i], i);
		}
	}
}

console.log(twoSumMap(nums, target))
