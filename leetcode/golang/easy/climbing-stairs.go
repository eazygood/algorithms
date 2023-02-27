package easy

func climbStairs(n int) int {
	dp := make(map[int]int, n+1)
	dp[0] = 1
	dp[1] = 1

	for i := 2; i <= n; i++ {
		dp[i] = dp[i-1] + dp[i-2]
	}

	return dp[n]
}

var memo map[int]int = make(map[int]int, 0)

func climbStairs2(n int) int {
	if n == 1 {
		return 1
	}

	if n == 2 {
		return 2
	}

	if n < 1 {
		return 0
	}

	if _, ok := memo[n]; ok {
		return memo[n]
	}

	memo[n] = climbStairs(n-1) + climbStairs(n-2)

	return memo[n]
}
