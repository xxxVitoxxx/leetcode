package main

import (
	"container/heap"
	"slices"
)

type minHeap []int

func newMinHeap(hand []int) *minHeap {
	h := make(minHeap, len(hand))
	copy(h, hand)
	return &h
}

func (h minHeap) Len() int {
	return len(h)
}

func (h minHeap) Less(i, j int) bool {
	return h[i] < h[j]
}

func (h minHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}

func (h minHeap) Peek() int {
	return h[0]
}

func (h *minHeap) Push(x any) {
	*h = append(*h, x.(int))
}

func (h *minHeap) Pop() any {
	value := (*h)[len(*h)-1]
	*h = (*h)[:len(*h)-1]
	return value
}

// time complexity: O(N² log N)
// space complexity: O(N)
func isNStraightHand(hand []int, groupSize int) bool {
	if len(hand)%groupSize != 0 {
		return false
	}

	mh := newMinHeap(hand)
	heap.Init(mh)
	for mh.Len() > 0 {
		gs := groupSize
		var temp []int

		for gs > 1 && mh.Len() > 0 {
			x := heap.Pop(mh).(int)
			for mh.Len() > 0 && x == mh.Peek() {
				temp = append(temp, heap.Pop(mh).(int))
			}

			if mh.Len() > 0 && x+1 == mh.Peek() {
				gs--
			} else {
				return false
			}
		}
		heap.Pop(mh)

		for _, t := range temp {
			heap.Push(mh, t)
		}
	}

	return true
}

// time complexity: O(N log N)
// space complexity: O(N)
func isNStraightHand2(hand []int, groupSize int) bool {
	if len(hand)%groupSize != 0 {
		return false
	}

	slices.Sort(hand)

	countMap := make(map[int]int)
	for _, card := range hand {
		countMap[card]++
	}

	for _, card := range hand {
		if countMap[card] == 0 {
			continue
		}

		for gs := range groupSize {
			if countMap[card+gs] == 0 {
				return false
			}

			countMap[card+gs]--
		}
	}

	return true
}

// time complexity: O(N log N)
// space complexity: O(N)
func isNStraightHand3(hand []int, groupSize int) bool {
	if len(hand)%groupSize != 0 {
		return false
	}

	countMap := make(map[int]int)
	for _, card := range hand {
		countMap[card]++
	}

	mh := &minHeap{}
	for card := range countMap {
		*mh = append(*mh, card)
	}

	heap.Init(mh)

	for mh.Len() > 0 {
		start := mh.Peek()
		for card := start; card < start+groupSize; card++ {
			if countMap[card] == 0 {
				return false
			}

			countMap[card]--
			if countMap[card] == 0 {
				if card != mh.Peek() {
					return false
				}

				heap.Pop(mh)
			}
		}
	}

	return true
}
