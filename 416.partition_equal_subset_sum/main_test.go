package main

import "testing"

func TestCanPartition(t *testing.T) {
	tests := []struct {
		name     string
		nums     []int
		expected bool
	}{{
		name:     "example1",
		nums:     []int{1, 5, 11, 5},
		expected: true,
	}, {
		name:     "example2",
		nums:     []int{1, 2, 3, 5},
		expected: false,
	}}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := canPartition(tt.nums)
			if got != tt.expected {
				t.Errorf("got %v, want %v", got, tt.expected)
			}
		})
	}
}
