package main

// Recursion
// time complexity: O(2ᴺ)
// space complexity: O(N)
func findTargetSumWays(nums []int, target int) int {
	var result int
	var dfs func(int, int)
	dfs = func(i, sum int) {
		if i == len(nums) {
			if sum == target {
				result++
			}

			return
		}

		dfs(i+1, sum+nums[i])
		dfs(i+1, sum-nums[i])
	}

	dfs(0, 0)

	return result
}

// Recursion + Memoization
// T is the range of the total.
// time complexity: O(NT)
// space complexity: O(NT)
func findTargetSumWays2(nums []int, target int) int {
	var total int
	for _, num := range nums {
		total += num
	}

	l := len(nums)
	memo := make([][]int, l)
	for i := range memo {
		memo[i] = make([]int, 2*total+1)
		for j := range memo[i] {
			memo[i][j] = -1
		}
	}

	var dfs func(int, int) int
	dfs = func(i, sum int) int {
		if i == l {
			if sum == target {
				return 1
			}
			return 0
		}

		if memo[i][total+sum] != -1 {
			return memo[i][total+sum]
		}

		memo[i][total+sum] = dfs(i+1, sum+nums[i]) + dfs(i+1, sum-nums[i])
		return memo[i][total+sum]
	}

	return dfs(0, 0)
}

// DP
// time complexity: O(NT)
// space complexity: O(NT)
func findTargetSumWays3(nums []int, target int) int {
	var total int
	for _, num := range nums {
		total += num
	}

	if target > total || target < -total {
		return 0
	}

	l := len(nums)
	dp := make([][]int, l+1)
	for i := range dp {
		dp[i] = make([]int, 2*total+1)
	}

	dp[0][total] = 1

	for i := range nums {
		for j := range 2*total + 1 {
			if dp[i][j] == 0 {
				continue
			}

			dp[i+1][j+nums[i]] += dp[i][j]
			dp[i+1][j-nums[i]] += dp[i][j]
		}
	}

	return dp[l][target+total]
}
