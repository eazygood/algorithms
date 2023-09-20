package easy

import "math"

// not me
func findMaxAverage(nums []int, k int) float64 {
	left := 1
	right := k
	average := 0.0
	sum := 0.0

	for i := 0; i < k; i++ {
		sum += float64(nums[i])
	}

	average = sum / float64(k)
	max := average

	for right < len(nums) {
		sum += float64(nums[right])
		sum -= float64(nums[left-1])
		average = sum / float64(k)

		max = Max(max, average)
		left++
		right++
	}

	return max
}

func findMaxAverage4(nums []int, k int) float64 {
	sum := 0

	for i := 0; i < k; i++ {
		sum += nums[i]
	}

	max := float64(sum)

	for i := k; i < len(nums); i++ {
		sum += (nums[i] - nums[i-k])

		max = float64(Max(max, float64(sum)))
	}

	return float64(max / float64(k))
}

func Max(a, b float64) float64 {
	if a > b {
		return a
	}

	return b
}

func findMaxAverage2(nums []int, k int) float64 {
	max := -99999999999999999.0

	for i := 0; i < len(nums)-k+1; i++ {
		cur := 0.0
		for j := 0; j < k; j++ {
			cur = cur + float64(nums[i+j])
		}

		max = math.Max(cur/float64(k), max)
	}

	return max
}

func findMaxAverage3(nums []int, k int) float64 {
	max := -99999999999999999.0
	numerator := float64(0)
	l := 0

	for i := 0; i < len(nums); i++ {
		numerator += float64(nums[i])

		if i < k-1 {
			continue
		}

		if (i-l)+1 > k {
			numerator -= float64(nums[l])
			l++
		}

		max = math.Max(numerator/float64(k), max)
	}

	return max
}
