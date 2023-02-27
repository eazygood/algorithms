package easy

func maxProfit(prices []int) int {
	lower := prices[0]
	diff := 0

	for _, p := range prices {
		lower = min(lower, p)
		diff = max(diff, p-lower)
	}

	return diff
}

// sliding window
func maxProfit1(prices []int) int {
	left := 0  // buy
	right := 1 // sell
	maxP := 0

	for left < len(prices)-1 {
		if right > len(prices)-1 {
			return maxP
		}

		if prices[left] < prices[right] {
			profit := prices[right] - prices[left]
			maxP = max(maxP, profit)
		} else {
			left = right
		}

		right += 1
	}

	return maxP
}

// brute force solution
func maxProfit2(prices []int) int {
	profit := 0

	for i := 0; i < len(prices); i++ {
		buy := prices[i]

		for j := i + 1; j < len(prices); j++ {
			sell := prices[j]

			if buy < sell {
				p := sell - buy

				if profit < p {
					profit = p
				}
			}
		}
	}

	return profit
}

func min(a, b int) int {
	if a < b {
		return a
	}

	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}

	return b
}
