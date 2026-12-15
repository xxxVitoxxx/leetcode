package main

import "testing"

func TestCarFleet(t *testing.T) {
	tests := []struct {
		name     string
		target   int
		position []int
		speed    []int
		expected int
	}{{
		name:     "example1",
		target:   12,
		position: []int{10, 8, 0, 5, 3},
		speed:    []int{2, 4, 1, 1, 3},
		expected: 3,
	}, {
		name:     "example2",
		target:   10,
		position: []int{3},
		speed:    []int{3},
		expected: 1,
	}, {
		name:     "example3",
		target:   100,
		position: []int{0, 2, 4},
		speed:    []int{4, 2, 1},
		expected: 1,
	}, {
		name:     "example4",
		target:   10,
		position: []int{6, 8},
		speed:    []int{3, 2},
		expected: 2,
	}}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := carFleet(tt.target, tt.position, tt.speed)
			if got != tt.expected {
				t.Errorf("got %v, want %v", got, tt.expected)
			}
		})
	}
}
