const subsets = function (nums) {
	const res = [[]];

	const backtrack = (first, current) => {
		for (let i = first; i < nums.length; i++) {
			current.push(nums[i]);

			// use distructure operator to clone 'current' value and save to 'res'
			res.push([...current]);

			// generate all other subsets for the current subset.
        	// increasing the position by one to avoid duplicates in 'res'
			backtrack(i + 1, current);

			// backtrack
			current.pop();
		}
	};

	backtrack(0, []);

	return res;
};