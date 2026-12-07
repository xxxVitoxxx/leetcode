package main

import (
	"cmp"
	"reflect"
	"slices"
	"testing"
)

func TestKClosest(t *testing.T) {
	tests := []struct {
		name     string
		points   [][]int
		k        int
		expected [][]int
	}{{
		name:     "example1",
		points:   [][]int{{1, 3}, {-2, 2}},
		k:        1,
		expected: [][]int{{-2, 2}},
	}, {
		name:     "example2",
		points:   [][]int{{3, 3}, {5, -1}, {-2, 4}},
		k:        2,
		expected: [][]int{{-2, 4}, {3, 3}},
	}, {
		name:     "example3",
		points:   [][]int{{10, 1}, {-5, -5}, {5, -3}},
		k:        2,
		expected: [][]int{{-5, -5}, {5, -3}},
	}}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := kClosest(tt.points, tt.k)
			slices.SortFunc(got, func(i, j []int) int {
				return cmp.Compare(i[0], j[0])
			})

			if !reflect.DeepEqual(got, tt.expected) {
				t.Errorf("got %v, want %v", got, tt.expected)
			}
		})
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := kClosest2(tt.points, tt.k)
			slices.SortFunc(got, func(i, j []int) int {
				return cmp.Compare(i[0], j[0])
			})

			if !reflect.DeepEqual(got, tt.expected) {
				t.Errorf("got %v, want %v", got, tt.expected)
			}
		})
	}
}
