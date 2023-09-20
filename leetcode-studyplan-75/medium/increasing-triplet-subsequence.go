package medium

import "math"

// not me
func increasingTriplet(nums []int) bool {
	if len(nums) < 3 {
		return false
	}

	fast := math.MaxInt32
	slow := math.MaxInt32

	for _, num := range nums {
		if num <= fast {
			fast = num
		} else if num <= slow {
			slow = num
		} else {
			return true
		}
	}

	return false
}

func increasingTriplet2(nums []int) bool {
	lower, middle, higher := math.MaxInt64, math.MaxInt64, math.MaxInt64

	lowerChanged, middleChanged, higherChanged := false, false, false

	for i := 0; i < len(nums); i++ {
		if nums[i] < lower || i == 0 {
			lower = nums[i]
			lowerChanged = true
			continue
		}

		if nums[i] > lower && nums[i] < middle {
			middle = nums[i]
			middleChanged = true
			continue
		}

		if nums[i] > middle && nums[i] < higher {
			higher = nums[i]
			higherChanged = true
		}

		if lowerChanged && middleChanged && higherChanged {
			return true
		}
	}

	if lowerChanged && middleChanged && higherChanged {
		return true
	}

	return false
}
