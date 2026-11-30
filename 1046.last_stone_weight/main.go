package main

import (
	"container/heap"
	"slices"
)

// time complexity: O(N² log N)
// space complexity: O(log N)
func lastStoneWeight(stones []int) int {
	slices.Sort(stones)

	for len(stones) > 1 {
		x, y := stones[len(stones)-2], stones[len(stones)-1]
		stones = stones[:len(stones)-2]
		stones = append(stones, y-x)
		slices.Sort(stones)
	}

	return stones[0]
}

// time complexity: O(N log N). Init is O(N). Push and Pop is O(log N).
// space complexity: O(1)
func lastStoneWeight2(stones []int) int {
	h := newMaxHeap(stones)
	heap.Init(h)

	for h.Len() > 1 {
		y := heap.Pop(h).(int)
		x := heap.Pop(h).(int)

		heap.Push(h, y-x)
	}

	return h.Peek()
}

type maxHeap []int

func newMaxHeap(stones []int) *maxHeap {
	h := maxHeap(stones)
	return &h
}

func (h *maxHeap) Push(x any) {
	*h = append(*h, x.(int))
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
	return (*h)[i] > (*h)[j]
}

func (h *maxHeap) Swap(i, j int) {
	(*h)[i], (*h)[j] = (*h)[j], (*h)[i]
}

func (h maxHeap) Peek() int {
	return (h)[0]
}
