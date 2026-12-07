package main

import (
	"container/heap"
	"slices"
)

// time complexity: O(N log N)
// space complexity: O(log N)
func kClosest(points [][]int, k int) [][]int {
	slices.SortFunc(points, func(i, j []int) int {
		return (i[0]*i[0] + i[1]*i[1]) - (j[0]*j[0] + j[1]*j[1])
	})
	return points[:k]
}

// time complexity: O(log N)
// space complexity: O(K)
func kClosest2(points [][]int, k int) [][]int {
	h := newMaxHeap()
	for _, point := range points {
		heap.Push(h, point)
		if h.Len() > k {
			heap.Pop(h)
		}
	}

	return *h
}

type maxHeap [][]int

func newMaxHeap() *maxHeap {
	return &maxHeap{}
}

func (h *maxHeap) Push(x any) {
	*h = append(*h, x.([]int))
}

func (h *maxHeap) Pop() any {
	value := (*h)[len(*h)-1]
	*h = (*h)[:len(*h)-1]
	return value
}

func (h *maxHeap) Len() int {
	return len(*h)
}

func (h *maxHeap) Less(i, j int) bool {
	return (*h)[i][0]*(*h)[i][0]+(*h)[i][1]*(*h)[i][1] > (*h)[j][0]*(*h)[j][0]+(*h)[j][1]*(*h)[j][1]
}

func (h *maxHeap) Swap(i, j int) {
	(*h)[i], (*h)[j] = (*h)[j], (*h)[i]
}
