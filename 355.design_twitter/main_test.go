package main

import (
	"reflect"
	"testing"
)

func TestDesignTwitter(t *testing.T) {
	t.Run("example1", func(t *testing.T) {
		twitter := Constructor()
		twitter.PostTweet(1, 5)
		tweetIds := twitter.GetNewsFeed(1)
		if !reflect.DeepEqual(tweetIds, []int{5}) {
			t.Errorf("got %v, want %v", tweetIds, []int{5})
		}

		twitter.Follow(1, 2)
		twitter.PostTweet(2, 6)
		tweetIds = twitter.GetNewsFeed(1)
		if !reflect.DeepEqual(tweetIds, []int{6, 5}) {
			t.Errorf("got %v, want %v", tweetIds, []int{5})
		}

		twitter.Unfollow(1, 2)
		tweetIds = twitter.GetNewsFeed(1)
		if !reflect.DeepEqual(tweetIds, []int{5}) {
			t.Errorf("got %v, want %v", tweetIds, []int{5})
		}
	})

	t.Run("example2", func(t *testing.T) {
		twitter := Constructor()
		twitter.PostTweet(1, 5)
		twitter.PostTweet(1, 3)
		twitter.PostTweet(1, 101)
		twitter.PostTweet(1, 13)
		twitter.PostTweet(1, 10)
		twitter.PostTweet(1, 2)
		twitter.PostTweet(1, 94)
		twitter.PostTweet(1, 505)
		twitter.PostTweet(1, 333)
		twitter.PostTweet(1, 22)
		twitter.PostTweet(1, 11)
		twitterIds := twitter.GetNewsFeed(1)
		if !reflect.DeepEqual(twitterIds, []int{11, 22, 333, 505, 94, 2, 10, 13, 101, 3}) {
			t.Errorf("got %v, want %v", twitterIds, []int{11, 22, 333, 505, 94, 2, 10, 13, 101, 3})
		}
	})

	t.Run("example3", func(t *testing.T) {
		twitter := Constructor()
		twitter.PostTweet(1, 10)
		twitter.PostTweet(1, 11)
		twitter.Follow(1, 2)
		twitter.Follow(1, 1)
		twitterIds := twitter.GetNewsFeed(1)
		if !reflect.DeepEqual(twitterIds, []int{11, 10}) {
			t.Errorf("got %v, want %v", twitterIds, []int{11, 10})
		}
	})
}
