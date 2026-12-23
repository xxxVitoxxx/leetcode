package main

import "container/heap"

type item struct {
	userId  int
	tweetId int
	index   int
	ts      int
}

type maxHeap []item

func (h maxHeap) Len() int {
	return len(h)
}

func (h maxHeap) Less(i, j int) bool {
	return h[i].ts > h[j].ts
}

func (h maxHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}

func (h *maxHeap) Push(x any) {
	*h = append(*h, x.(item))
}

func (h *maxHeap) Pop() any {
	value := (*h)[len(*h)-1]
	*h = (*h)[:len(*h)-1]
	return value
}

type tweet struct {
	id int
	ts int
}

type Twitter struct {
	timestamp  int
	userTweets map[int][]tweet
	following  map[int]map[int]struct{}
}

func Constructor() Twitter {
	return Twitter{
		timestamp:  0,
		userTweets: make(map[int][]tweet),
		following:  make(map[int]map[int]struct{}),
	}
}

// time complexity: O(1)
func (this *Twitter) PostTweet(userId int, tweetId int) {
	this.timestamp++
	this.userTweets[userId] = append(this.userTweets[userId], tweet{tweetId, this.timestamp})
}

// time complexity: O(F + 10 Log F). F is the numbers of followee
func (this *Twitter) GetNewsFeed(userId int) []int {
	mh := &maxHeap{}

	push := func(id int) {
		lastIndex := len(this.userTweets[id]) - 1
		if lastIndex < 0 {
			return
		}

		*mh = append(*mh, item{
			userId:  id,
			tweetId: this.userTweets[id][lastIndex].id,
			index:   lastIndex,
			ts:      this.userTweets[id][lastIndex].ts,
		})
	}

	push(userId)
	for followee := range this.following[userId] {
		push(followee)
	}

	heap.Init(mh)

	result := make([]int, 0, 10)
	for mh.Len() > 0 && len(result) < 10 {
		top := heap.Pop(mh).(item)
		result = append(result, top.tweetId)

		prevIndex := top.index - 1
		if prevIndex < 0 {
			continue
		}

		heap.Push(mh, item{
			userId:  top.userId,
			tweetId: this.userTweets[top.userId][prevIndex].id,
			index:   prevIndex,
			ts:      this.userTweets[top.userId][prevIndex].ts,
		})
	}

	return result
}

// time complexity: O(1)
func (this *Twitter) Follow(followerId int, followeeId int) {
	if followerId == followeeId {
		return
	}

	if this.following[followerId] == nil {
		this.following[followerId] = make(map[int]struct{})
	}

	this.following[followerId][followeeId] = struct{}{}
}

// time complexity: O(1)
func (this *Twitter) Unfollow(followerId int, followeeId int) {
	delete(this.following[followerId], followeeId)
}

/**
 * Your Twitter object will be instantiated and called as such:
 * obj := Constructor();
 * obj.PostTweet(userId,tweetId);
 * param_2 := obj.GetNewsFeed(userId);
 * obj.Follow(followerId,followeeId);
 * obj.Unfollow(followerId,followeeId);
 */
