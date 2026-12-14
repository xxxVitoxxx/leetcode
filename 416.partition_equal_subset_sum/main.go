package main

// DP
// time complexity: O(NT)
// space complexity: O(T). T is the target
func canPartition(nums []int) bool {
	var total int
	for _, num := range nums {
		total += num
	}

	if total%2 != 0 {
		return false
	}

	target := total / 2
	dp := make([]bool, target+1)
	dp[0] = true

	for _, num := range nums {
		for t := target; t >= num; t-- {
			if dp[t-num] {
				dp[t] = true
			}
		}
	}

	return dp[target]
}
