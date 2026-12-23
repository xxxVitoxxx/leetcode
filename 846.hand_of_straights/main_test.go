package main

import "testing"

func TestIsNStraightHand(t *testing.T) {
	tests := []struct {
		name      string
		hand      []int
		groupSize int
		expected  bool
	}{{
		name:      "example1",
		hand:      []int{1, 2, 3, 6, 2, 3, 4, 7, 8},
		groupSize: 3,
		expected:  true,
	}, {
		name:      "example2",
		hand:      []int{1, 2, 3, 4, 5},
		groupSize: 4,
		expected:  false,
	}, {
		name:      "example3",
		hand:      []int{8, 10, 12},
		groupSize: 3,
		expected:  false,
	}}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isNStraightHand(tt.hand, tt.groupSize)
			if got != tt.expected {
				t.Errorf("got %v, want %v", got, tt.expected)
			}
		})
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isNStraightHand2(tt.hand, tt.groupSize)
			if got != tt.expected {
				t.Errorf("got %v, want %v", got, tt.expected)
			}
		})
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isNStraightHand3(tt.hand, tt.groupSize)
			if got != tt.expected {
				t.Errorf("got %v, want %v", got, tt.expected)
			}
		})
	}
}
