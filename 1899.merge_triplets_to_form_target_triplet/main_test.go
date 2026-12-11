package main

import "testing"

func TestMergeTriplets(t *testing.T) {
	tests := []struct {
		name     string
		triplets [][]int
		target   []int
		expected bool
	}{{
		name:     "example1",
		triplets: [][]int{{2, 5, 3}, {1, 8, 4}, {1, 7, 5}},
		target:   []int{2, 7, 5},
		expected: true,
	}, {
		name:     "example2",
		triplets: [][]int{{3, 4, 5}, {4, 5, 6}},
		target:   []int{3, 2, 5},
		expected: false,
	}, {
		name:     "example3",
		triplets: [][]int{{2, 5, 3}, {2, 3, 4}, {1, 2, 5}, {5, 2, 3}},
		target:   []int{5, 5, 5},
		expected: true,
	}, {
		name:     "example4",
		triplets: [][]int{{1, 3, 1}},
		target:   []int{1, 3, 2},
		expected: false,
	}}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := mergeTriplets(tt.triplets, tt.target)
			if got != tt.expected {
				t.Errorf("got %v, want %v", got, tt.expected)
			}
		})
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := mergeTriplets2(tt.triplets, tt.target)
			if got != tt.expected {
				t.Errorf("got %v, want %v", got, tt.expected)
			}
		})
	}
}
