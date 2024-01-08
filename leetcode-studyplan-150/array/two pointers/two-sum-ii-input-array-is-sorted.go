package twopointers

func twoSum(nums []int, target int) []int {
	low, high := 0, len(nums)-1
	res := make([]int, 0)

	for low < high {
		sum := nums[low] + nums[high]

		if sum == target {
			res = append(res, low+1, high+1)
			return res
		} else if sum < target {
			low += 1
		} else {
			high -= 1
		}
	}

	return res
}
