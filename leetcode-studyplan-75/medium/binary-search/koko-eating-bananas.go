package binarysearch

import "math"

// not me
func minEatingSpeed(piles []int, h int) int {
	left := 1
	right := findMax(piles)
	res := right

	for left <= right {
		k := left + (right-left)/2
		hours := 0

		for _, p := range piles {
			hours += p / k
			p = p % k
			if p > 0 {
				hours += 1
			}
		}

		if hours <= h {
			res = min(res, k)
			right = k - 1
		} else {
			left = k + 1
		}
	}

	return res
}
func minEatingSpeed2(piles []int, h int) int {
	if len(piles) > h {
		return 0
	}

	left := 1               // starting from 1 speed / h
	right := findMax(piles) // find maximum speed per h
	res := right            // initially it should be max ours

	for left <= right {
		k := (right + left) / 2 // get middle speed per h
		hours := 0              // set 0 hours

		for _, p := range piles { // loop over piles
			h := float64(p) / float64(k) // calculate hours per eating speed
			hours += int(math.Ceil(h))   // ceil number and set to hours
		}

		if hours <= h { // if hours less than provided hours
			res = min(res, k) // update our result
			right = k - 1     // should move to left
		} else {
			left = k + 1 // shoud move to right
		}
	}

	return res
}

func findMax(nums []int) int {
	count := 0

	for _, n := range nums {
		count = max(count, n)
	}

	return count
}

func max(a, b int) int {
	if a > b {
		return a
	}

	return b
}

func min(a, b int) int {
	if a > b {
		return b
	}

	return a
}
