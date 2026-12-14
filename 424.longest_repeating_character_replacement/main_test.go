package main

import "testing"

func TestCharacterReplacement(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		k        int
		expected int
	}{{
		name:     "example1",
		s:        "ABAB",
		k:        2,
		expected: 4,
	}, {
		name:     "example2",
		s:        "AABABBA",
		k:        1,
		expected: 4,
	}, {
		name:     "example3",
		s:        "AABACAC",
		k:        2,
		expected: 6,
	}}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := characterReplacement(tt.s, tt.k)
			if got != tt.expected {
				t.Errorf("got %v, want %v", got, tt.expected)
			}
		})
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := characterReplacement2(tt.s, tt.k)
			if got != tt.expected {
				t.Errorf("got %v, want %v", got, tt.expected)
			}
		})
	}
}
