package main

import "testing"

func TestMaxProfit(t *testing.T) {
	tests := []struct {
		name     string
		prices   []int
		expected int
	}{{
		name:     "example1",
		prices:   []int{1, 2, 3, 0, 2},
		expected: 3,
	}, {
		name:     "example2",
		prices:   []int{1},
		expected: 0,
	}, {
		name:     "example3",
		prices:   []int{1, 2, 5, 3},
		expected: 4,
	}}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maxProfit(tt.prices)
			if got != tt.expected {
				t.Errorf("got %v, want %v", got, tt.expected)
			}
		})
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maxProfit2(tt.prices)
			if got != tt.expected {
				t.Errorf("got %v, want %v", got, tt.expected)
			}
		})
	}
}
