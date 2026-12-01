package main

import "testing"

func TestLeastInterval(t *testing.T) {
	tests := []struct {
		name     string
		tasks    []byte
		n        int
		expected int
	}{{
		name:     "example1",
		tasks:    []byte{'A', 'A', 'A', 'B', 'B', 'B'},
		n:        2,
		expected: 8,
	}, {
		name:     "example2",
		tasks:    []byte{'A', 'C', 'A', 'B', 'D', 'B'},
		n:        1,
		expected: 6,
	}, {
		name:     "example3",
		tasks:    []byte{'A', 'A', 'A', 'B', 'B', 'B'},
		n:        3,
		expected: 10,
	}, {
		name:     "example4",
		tasks:    []byte{'B', 'C', 'D', 'A', 'A', 'A', 'A', 'G'},
		n:        1,
		expected: 8,
	}}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := leastInterval(tt.tasks, tt.n)
			if got != tt.expected {
				t.Errorf("got %v, want %v", got, tt.expected)
			}
		})
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := leastInterval2(tt.tasks, tt.n)
			if got != tt.expected {
				t.Errorf("got %v, want %v", got, tt.expected)
			}
		})
	}
}
