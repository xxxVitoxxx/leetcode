package main

// Recursion + Memoization
// time complexity: O(N)
// space complexity: O(N)
func maxProfit(prices []int) int {
	n := len(prices)
	memo := make([][2]int, n)
	for i := range memo {
		memo[i] = [2]int{-1, -1}
	}

	var dfs func(int, int) int
	dfs = func(i, holding int) int {
		if i >= n {
			return 0
		}

		if memo[i][holding] != -1 {
			return memo[i][holding]
		}

		best := dfs(i+1, holding)
		if holding == 1 {
			// i+2 -> skip cooldown
			best = max(best, prices[i]+dfs(i+2, 0))
		} else {
			best = max(best, -prices[i]+dfs(i+1, 1))
		}

		memo[i][holding] = best
		return best
	}

	return dfs(0, 0)
}

// DP
// time complexity: O(N)
// space complexity: O(N)
func maxProfit2(prices []int) int {
	n := len(prices)
	dp := make([][3]int, n)
	// index 1 -> hold
	// index 2 -> sold
	// index 3 -> cooldown
	dp[0][0] = -prices[0]

	for i := 1; i < n; i++ {
		dp[i][0] = max(dp[i-1][0], dp[i-1][2]-prices[i])
		dp[i][1] = dp[i-1][0] + prices[i]
		dp[i][2] = max(dp[i-1][2], dp[i-1][1])
	}

	return max(dp[n-1][1], dp[n-1][2])
}
