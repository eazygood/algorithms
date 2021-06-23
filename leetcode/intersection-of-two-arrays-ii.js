/**
 * @param {number[]} nums1
 * @param {number[]} nums2
 * @return {number[]}
 */
 const intersect = function(nums1, nums2) {
	const res = [];
    const nums = [...nums1];
	for (const num of nums) {
		if (nums2.includes(num)) {
			res.push(num);

            nums2.splice(nums2.indexOf(num), 1)
		}
	}
	
	return res;
};

// intersect([1,2,2,1], [2]);
// intersect([3,1,2], [1,1]);
intersect([1,2,2,1], [2,2]);

/*
[1,2,2,1]
[2,2]
[4,9,5]
[9,4,9,8,4]
[1,2,2,1]
[2]
[3,1,2]
[1,1]
*/
