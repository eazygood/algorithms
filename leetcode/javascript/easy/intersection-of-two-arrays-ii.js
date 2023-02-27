/**
 * @param {number[]} nums1
 * @param {number[]} nums2
 * @return {number[]}
 */
var intersect2 = function(nums1, nums2) {
    const map = {};
  for (let i =0; i < nums1.length; i++) {
      map[nums1[i]] = (map[nums1[i]] + 1)  || 1
  }

  const ans =[];
  for (let i = 0; i < nums2.length; i++) {
      const num = nums2[i];
      if (map[num] && map[num] !== 0) {
          ans.push(num);
          map[num]--;
      }
  }

  return ans;
};

const intersect = function(nums1, nums2) {
    const res = [];
	for (const num of [...nums1]) {
		if (nums2.includes(num)) {
			res.push(num);
            
            nums2.splice(nums2.indexOf(num), 1)
		}
	}
	
	return res;
};