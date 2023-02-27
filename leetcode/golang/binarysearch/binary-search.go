package binarysearch

/*
left + (right - left) / 2  is faster than (left + right) / 2
since (left + right)  migth cause overflow  issue if both left and right are very large
*/
func search(nums []int, target int) int {
	left := 0
	right := len(nums) - 1

	for left <= right {
		mid := left + (right-left)/2

		v := nums[mid]

		if v == target {
			return mid
		}

		if target > v {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}

	return -1
}

func search3(nums []int, target int) int {
	left := 0
	right := len(nums) - 1

	for left <= right {
		mid := (left + right) / 2

		if nums[mid] == target {
			return mid
		}

		if target > nums[mid] {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}

	return -1
}

func search2(nums []int, target int) int {
	left := 0
	right := len(nums) - 1

	for left <= right {
		if target == nums[left] {
			return left
		}

		if target == nums[right] {
			return right
		}

		left++
		right--
	}

	return -1
}
