package main

// time complexity: O(N)
// space complexity: O(1)
func mergeTriplets(triplets [][]int, target []int) bool {
	var found [3]bool
	for _, triple := range triplets {
		if target[0] == triple[0] && target[1] >= triple[1] && target[2] >= triple[2] {
			found[0] = true
		}

		if target[0] >= triple[0] && target[1] == triple[1] && target[2] >= triple[2] {
			found[1] = true
		}

		if target[0] >= triple[0] && target[1] >= triple[1] && target[2] == triple[2] {
			found[2] = true
		}
	}

	return found[0] && found[1] && found[2]
}

// time complexity: O(N)
// space complexity: O(1)
func mergeTriplets2(triplets [][]int, target []int) bool {
	var found [3]bool
	for _, triple := range triplets {
		if triple[0] > target[0] || triple[1] > target[1] || triple[2] > target[2] {
			continue
		}

		for i := range found {
			if triple[i] == target[i] {
				found[i] = true
			}
		}
	}

	return found[0] && found[1] && found[2]
}
