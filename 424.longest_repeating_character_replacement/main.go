package main

// time complexity: O(N)
// space complexity: O(1)
func characterReplacement(s string, k int) int {
	var count [26]int
	var left, result int
	for right := range s {
		count[s[right]-'A']++

		for (right-left+1)-getMaxCount(count) > k {
			count[s[left]-'A']--
			left++
		}

		result = max(result, right-left+1)
	}
	return result
}

func getMaxCount(count [26]int) int {
	var result int
	for _, c := range count {
		if c == 0 {
			continue
		}

		result = max(result, c)
	}
	return result
}

// time complexity: O(N)
// space complexity: O(1)
func characterReplacement2(s string, k int) int {
	var count [26]int
	var left, maxCount, result int
	for right := range s {
		count[s[right]-'A']++
		maxCount = max(maxCount, count[s[right]-'A'])

		for (right-left+1)-maxCount > k {
			count[s[left]-'A']--
			left++
		}

		result = max(result, right-left+1)
	}
	return result
}
