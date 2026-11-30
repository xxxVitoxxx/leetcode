package main

import "testing"

func TestLastStoneWeight(t *testing.T) {
	tests := []struct {
		name     string
		stones   []int
		expected int
	}{{
		name:     "example1",
		stones:   []int{2, 7, 4, 1, 8, 1},
		expected: 1,
	}, {
		name:     "example2",
		stones:   []int{1},
		expected: 1,
	}}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := lastStoneWeight(tt.stones)
			if got != tt.expected {
				t.Errorf("got %v want %v", got, tt.expected)
			}
		})
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := lastStoneWeight2(tt.stones)
			if got != tt.expected {
				t.Errorf("got %v want %v", got, tt.expected)
			}
		})
	}
}
