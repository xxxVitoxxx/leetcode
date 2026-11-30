package main

import (
	"reflect"
	"testing"
)

func TestInorderTraversal(t *testing.T) {
	tests := []struct {
		name     string
		root     *TreeNode
		expected []int
	}{{
		name: "example1",
		root: &TreeNode{
			Val: 1,
			Right: &TreeNode{
				Val: 2,
				Left: &TreeNode{
					Val: 3,
				},
			},
		},
		expected: []int{1, 3, 2},
	}, {
		name: "example2",
		root: &TreeNode{
			Val: 1,
			Left: &TreeNode{
				Val: 2,
				Left: &TreeNode{
					Val: 4,
				},
				Right: &TreeNode{
					Val: 5,
					Left: &TreeNode{
						Val: 6,
					},
					Right: &TreeNode{
						Val: 7,
					},
				},
			},
			Right: &TreeNode{
				Val: 3,
				Right: &TreeNode{
					Val: 8,
					Left: &TreeNode{
						Val: 9,
					},
				},
			},
		},
		expected: []int{4, 2, 6, 5, 7, 1, 3, 9, 8},
	}, {
		name:     "example3",
		root:     nil,
		expected: nil,
	}, {
		name: "example4",
		root: &TreeNode{
			Val: 1,
		},
		expected: []int{1},
	}}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := inorderTraversal(tt.root)
			if got != nil && tt.expected != nil {
				if !reflect.DeepEqual(got, tt.expected) {
					t.Errorf("got %v, want %v", got, tt.expected)
				}
			} else if (got == nil && tt.expected != nil) || (got != nil && tt.expected == nil) {
				t.Errorf("got %v, want %v", got, tt.expected)
			}
		})
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := inorderTraversal2(tt.root)
			if got != nil && tt.expected != nil {
				if !reflect.DeepEqual(got, tt.expected) {
					t.Errorf("got %v, want %v", got, tt.expected)
				}
			} else if (got == nil && tt.expected != nil) || (got != nil && tt.expected == nil) {
				t.Errorf("got %v, want %v", got, tt.expected)
			}
		})
	}
}
