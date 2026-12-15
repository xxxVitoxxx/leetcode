package main

import (
	"slices"
)

// time complexity: O(N log N)
// space complexity: O(N)
func carFleet(target int, position []int, speed []int) int {
	indices := make([]int, len(position))
	for i := range indices {
		indices[i] = i
	}

	slices.SortFunc(indices, func(a, b int) int {
		return position[b] - position[a]
	})

	var fleet int
	var lastTime float64
	for _, index := range indices {
		t := float64(target-position[index]) / float64(speed[index])
		if t > lastTime {
			fleet++
			lastTime = t
		}
	}

	return fleet
}
