/**
 * @param {number[]} nums1
 * @param {number[]} nums2
 * @return {number[]}
 */
const nextGreaterElement = function(nums1, nums2) {
    const res = [];
    for (let num of nums1) {
            let x = -1;

            for (let j = nums2.length-1;nums2[j] != num; j--) {
                if (nums2[j] > num) {
                    x = nums2[j];
                }
            }

            res.push(x)
           
    }


    return res;
};

const nextGreaterElement2 = function(nums1, nums2) {
    const res = [];
    for (let num of nums1) {
            const index = nums2.indexOf(num);

            if (index !== -1) {
                const arr = nums2.slice(index, nums2.length);
                const val = arr.find(a => a > num);

                res.push(val ? val : -1)
            }
           
    }


    return res;
};