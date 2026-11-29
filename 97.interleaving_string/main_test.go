package main

import "testing"

func TestIsInterleave(t *testing.T) {
	tests := []struct {
		name     string
		s1       string
		s2       string
		s3       string
		expected bool
	}{{
		name:     "example1",
		s1:       "aabcc",
		s2:       "dbbca",
		s3:       "aadbbcbcac",
		expected: true,
	}, {
		name:     "example2",
		s1:       "aabcc",
		s2:       "dbbca",
		s3:       "aadbbbaccc",
		expected: false,
	}, {
		name:     "example3",
		s1:       "",
		s2:       "",
		s3:       "",
		expected: true,
	}, {
		name:     "example4",
		s1:       "bbaabacacbabcbaa",
		s2:       "abccccbaccaca",
		s3:       "bbccccababaaccacaccbaababcbaa",
		expected: false,
	}}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isInterleave(tt.s1, tt.s2, tt.s3)
			if got != tt.expected {
				t.Errorf("got %v, want %v", got, tt.expected)
			}
		})
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isInterleave2(tt.s1, tt.s2, tt.s3)
			if got != tt.expected {
				t.Errorf("got %v, want %v", got, tt.expected)
			}
		})
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isInterleave3(tt.s1, tt.s2, tt.s3)
			if got != tt.expected {
				t.Errorf("got %v, want %v", got, tt.expected)
			}
		})
	}
}
