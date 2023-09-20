package medium

import "sort"

// almost me // space O(1)
func maxOperations(nums []int, k int) int {
	sort.Ints(nums)
	l := 0
	r := len(nums) - 1
	count := 0

	for l < r {
		sum := nums[l] + nums[r]

		if sum == k {
			count += 1
			r -= 1
			l += 1
		} else if sum < k {
			l += 1
		} else {
			r -= 1
		}
	}

	return count
}

// Space O(n) Time O(n)
func maxOperations2(nums []int, k int) int {
	hash := make(map[int]int)
	counts := 0

	for _, n := range nums {
		v, ok := hash[k-n]
		if !ok || v < 1 {
			hash[n]++
			continue
		}

		counts++
		hash[k-n]--
	}

	return counts
}
