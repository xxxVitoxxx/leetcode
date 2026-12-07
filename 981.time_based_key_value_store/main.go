package main

type data struct {
	timestamp int
	value     string
}

type TimeMap struct {
	store map[string][]data
}

func Constructor() TimeMap {
	return TimeMap{
		store: make(map[string][]data),
	}
}

// time complexity: O(1)
// space complexity: O(N)
func (this *TimeMap) Set(key string, value string, timestamp int) {
	this.store[key] = append(this.store[key], data{
		timestamp: timestamp,
		value:     value,
	})
}

// time complexity: O(log K). K is the length of the key's data
func (this *TimeMap) Get(key string, timestamp int) string {
	var result string
	left, right := 0, len(this.store[key])-1
	for left <= right {
		mid := left + (right-left)/2
		if timestamp >= this.store[key][mid].timestamp {
			result = this.store[key][mid].value
			left = mid + 1
		} else {
			right = mid - 1
		}
	}

	return result
}
