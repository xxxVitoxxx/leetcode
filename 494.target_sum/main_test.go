package main

import "testing"

func TestFindTargetSumWays(t *testing.T) {
	tests := []struct {
		name     string
		nums     []int
		target   int
		expected int
	}{{
		name:     "example1",
		nums:     []int{1, 1, 1, 1, 1},
		target:   3,
		expected: 5,
	}, {
		name:     "example2",
		nums:     []int{1},
		target:   1,
		expected: 1,
	}, {
		name:     "example3",
		nums:     []int{1, 0},
		target:   1,
		expected: 2,
	}, {
		name:     "example4",
		nums:     []int{1},
		target:   2,
		expected: 0,
	}}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := findTargetSumWays(tt.nums, tt.target)
			if got != tt.expected {
				t.Errorf("got %v, want %v", got, tt.expected)
			}
		})
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := findTargetSumWays2(tt.nums, tt.target)
			if got != tt.expected {
				t.Errorf("got %v, want %v", got, tt.expected)
			}
		})
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := findTargetSumWays3(tt.nums, tt.target)
			if got != tt.expected {
				t.Errorf("got %v, want %v", got, tt.expected)
			}
		})
	}
}
