package main

import "container/heap"

// A _ _ A _ _ A (假設 n = 2 且A是出現最多次的字母，那結果會是 `(3-1)*(n+1)+1`)
// 扣掉最後面的A 會像這樣 A _ _ A _ _ 等於前兩個A都會帶n的空位 -> (3-1)*(n+1)
//
// A B _ A B _ A B (當出現最多次字母有多個那結果會是 `(3-1)*(n+1)+2` )
// (最多次數-1)*(n+1)+出現最多次數的字母有幾種
//
// 如果任務種類很多，就不會發生 IDLE
// n = 2
// A B C A B D 套用公式會得到 4 ，但因種類很多，所以實際上結果為 len(tasks)
//
// max(tasks, (最多次數-1)*(n+1)+出現最多次數的字母有幾種)
//
// N is the number of the tasks
// time complexity: O(N)
// space complexity: O(1)
func leastInterval(tasks []byte, n int) int {
	var maxFreq int
	var count [26]int
	for _, task := range tasks {
		count[task-'A']++
		maxFreq = max(maxFreq, count[task-'A'])
	}

	var maxCount int
	for _, c := range count {
		if c == maxFreq {
			maxCount++
		}
	}

	return max(len(tasks), (maxFreq-1)*(n+1)+maxCount)
}

// N is the number of the tasks, ans K is the number of task type
// Priority Queue / Max Heap
// time complexity: O(N log K)
// space complexity: O(K)
func leastInterval2(tasks []byte, n int) int {
	var count [26]int
	for _, task := range tasks {
		count[task-'A']++
	}

	h := newMaxHeap()
	for _, c := range count {
		if c == 0 {
			continue
		}

		heap.Push(h, c)
	}

	var times int
	for h.Len() > 0 {
		var done int
		var remaining []int
		for i := 0; i <= n && h.Len() > 0; i++ {
			done++

			value := heap.Pop(h).(int)
			if value > 1 {
				remaining = append(remaining, value-1)
			}
		}

		for _, r := range remaining {
			heap.Push(h, r)
		}

		if h.Len() > 0 {
			times += n + 1
		} else {
			times += done
		}
	}

	return times
}

type maxHeap []int

func newMaxHeap() *maxHeap {
	return &maxHeap{}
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
