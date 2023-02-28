/**
 * @param {number[]} nums
 * @param {number} k
 * @return {boolean}
 */
const checkSubarraySum = function(nums, k) {
  if (nums.length < 1) {
      return false;
  }

  let set = new Set();
  let sum = 0;
  let prevRem = 0;

  for (let i = 0; i < nums.length;i++) {
      sum += nums[i]
      let curRem = sum % k

      if (set.has(curRem)) {
          return true;
      }

      set.add(prevRem);
      prevRem = curRem;
  }


  return false;
};

 const checkSubarraySum5 = function(nums, k) {
    let sum = 0;
    const map = new Map();
      // to cover cases where the first element is a multible as we
      // want a sub array of two elements , 
      // try this test case nums = [23,2,4,6,6] , k = 7 
      // ==> without that line we won't be able to detect subarrays 
      // that start from the beginning.
    map.set(0,-1)

    for (let i = 0; i < nums.length; i++) {
        sum += nums[i]
        let r = sum % k

        if (!map.has(r)) {
            map.set(r, i)
        } else if (i - map.get(r) > 1) {
            return true;
        }
    }

    return false;

};

const checkSubarraySum4 = function(nums, k) {
    const set = new Set();
    let sum = 0;
    let surplus = 0;

    for (let i =0; i< nums.length;i++) {
      sum += nums[i];
      sum %= k
      if (set.has(sum)) {
          return true;
      }

      set.add(surplus);
      surplus = sum;
    }

    return false;
};
const checkSubarraySum3 = function(nums, k) {
 const leftSum = [];
 const n = nums.length;
  let sum = 0;
 for (let i =0; i < n; i++) {
      sum += nums[i];
      leftSum[i] = sum;
 }

 const map = new Map();

 for (let i = 0; i< n;i++) {
     const mod = leftSum[i] % k

      if (mod  === 0 && i !== 0) {
          return true;
      }


      if (!map.has(mod)) {
          map.set(mod, i);
      } else {
          let prev = map.get(mod);
          if (prev  < i - 1) {
              return true;
          }
      }
 }

 return false;
};

const checkSubarraySum2 = function(nums, k) {
  // at least two in array
  // sum / k == integer

  const n = nums.length;
  const map = {};

  for (let i = 0; i < n; i++) {
      const num = nums[i]
      let tmpArr = [num];
      let tmpSum = 0;

      for (let j = i+1; j < n; j++) {
           tmpArr.push(nums[j])
           let sum = tmpArr.reduce((a,b) => a+b, 0);

           if (Number.isInteger(sum / k) && tmpArr.length > 0) {
               console.log(tmpArr.length, tmpArr);
               return true
           }
      }
  }

  return false;
};