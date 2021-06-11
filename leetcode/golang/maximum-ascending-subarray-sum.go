func maxAscendingSum(nums []int) int {
	temp := nums[0]
	res := 0

	for i := 1; i < len(nums); i++ {
		if nums[i] > nums[i-1] {
			temp += nums[i]
		} else {
			if res > temp {
				res = res
			} else {
				res = temp
			}

			temp = nums[i]
		}
	}

	if res > temp {
		return res
	} else {
		return temp
	}
}

/*

Input: nums = [10,20,30,5,10,50]
Output: 65
Explanation: [5,10,50] is the ascending subarray with the maximum sum of 65.

*/
