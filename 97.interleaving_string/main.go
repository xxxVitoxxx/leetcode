package main

// Brute Force will TLE
// M is the length of s1 and N is the length of s2.
// time complexity: O(2ᴹ⁺ᴺ)
// space complexity: O(M+N)
func isInterleave(s1 string, s2 string, s3 string) bool {
	if len(s1)+len(s2) != len(s3) {
		return false
	}

	return dfs(0, s1, 0, s2, s3, "")
}

func dfs(i int, s1 string, j int, s2, s3, result string) bool {
	if result == s3 && i == len(s1) && j == len(s2) {
		return true
	}

	var answer bool
	if i < len(s1) {
		answer = dfs(i+1, s1, j, s2, s3, result+string(s1[i]))
	}

	if !answer && j < len(s2) {
		answer = dfs(i, s1, j+1, s2, s3, result+string(s2[j]))
	}

	return answer
}

// recursion with memoization
// time complexity: O(MN)
// space complexity: O(MN)
func isInterleave2(s1 string, s2 string, s3 string) bool {
	n1, n2 := len(s1), len(s2)
	if n1+n2 != len(s3) {
		return false
	}

	memo := make([][]int, n1+1)
	for i := range memo {
		memo[i] = make([]int, n2+1)
		for j := range memo[i] {
			memo[i][j] = -1
		}
	}

	var dfs func(int, int) bool
	dfs = func(i, j int) bool {
		if i == n1 && j == n2 {
			return true
		}

		if memo[i][j] != -1 {
			return memo[i][j] == 1
		}

		k := i + j
		ok := (i < n1 && s1[i] == s3[k] && dfs(i+1, j)) ||
			(j < n2 && s2[j] == s3[k] && dfs(i, j+1))
		if ok {
			memo[i][j] = 1
		} else {
			memo[i][j] = 0
		}

		return ok
	}

	return dfs(0, 0)
}

// 2D DP
// time complexity: O(MN)
// space complexity: O(MN)
func isInterleave3(s1 string, s2 string, s3 string) bool {
	n1, n2 := len(s1), len(s2)
	if n1+n2 != len(s3) {
		return false
	}

	dp := make([][]bool, n1+1)
	for i := range dp {
		dp[i] = make([]bool, n2+1)
	}

	for i := 0; i <= n1; i++ {
		for j := 0; j <= n2; j++ {
			if i == 0 && j == 0 {
				dp[i][j] = true
				continue
			}

			k := i + j - 1
			if i == 0 {
				dp[i][j] = dp[i][j-1] && s2[j-1] == s3[k]
			} else if j == 0 {
				dp[i][j] = dp[i-1][j] && s1[i-1] == s3[k]
			} else {
				dp[i][j] = (dp[i][j-1] && s2[j-1] == s3[k]) || (dp[i-1][j] && s1[i-1] == s3[k])
			}
		}
	}

	return dp[n1][n2]
}
