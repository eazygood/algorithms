package medium

// dynamic programming
func getMoneyAmount(n int) int {
	dp := make([][]int, n+1)

	for i, _ := range dp {
		dp[i] = make([]int, n+1)
	}

	for diff := 1; diff < n; diff++ {
		for i := 1; i <= n-diff; i++ {
			j := i + diff
			dp[i][j] = j * j
			for k := i; k < j; k++ {
				dp[i][j] = min(dp[i][j], max(dp[i][k-1], dp[k+1][j])+k)
			}
		}
	}

	return dp[1][n]
}

func max(a, b int) int {
	if a > b {
		return a
	}

	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}

	return b
}
