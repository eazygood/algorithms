package easy

// not me
func largestAltitude(gain []int) int {
	if len(gain) < 1 {
		return 0
	}

	start, high := 0, 0

	for i := 0; i < len(gain); i++ {
		start = start + gain[i]
		if start > high {
			high = start
		}
	}

	return high
}

// myself
func largestAltitude2(gain []int) int {
	if len(gain) < 1 {
		return 0
	}

	prefixSum := []int{0}
	high := 0

	for i := 0; i < len(gain); i++ {
		sum := prefixSum[i] + gain[i]
		prefixSum = append(prefixSum, sum)
		high = max(high, sum)
	}

	return high
}

func max(a, b int) int {
	if a > b {
		return a
	}

	return b
}
