package main

import "testing"

func TestTimeMap(t *testing.T) {
	t.Run("example1", func(t *testing.T) {
		tm := Constructor()
		tm.Set("foo", "bar", 1)
		got := tm.Get("foo", 1)
		if got != "bar" {
			t.Errorf("got %v, want %v", got, "bar")
		}
		got = tm.Get("foo", 3)
		if got != "bar" {
			t.Errorf("got %v, want %v", got, "bar")
		}

		tm.Set("foo", "bar2", 4)
		got = tm.Get("foo", 4)
		if got != "bar2" {
			t.Errorf("got %v, want %v", got, "bar2")
		}
		got = tm.Get("foo", 5)
		if got != "bar2" {
			t.Errorf("got %v, want %v", got, "bar2")
		}

		got = tm.Get("goo", 1)
		if got != "" {
			t.Errorf("got %v, want: %v", got, "")
		}
	})

	t.Run("example2", func(t *testing.T) {
		tm := Constructor()
		tm.Set("love", "high", 10)
		tm.Set("love", "low", 20)

		got := tm.Get("love", 5)
		if got != "" {
			t.Errorf("got %v, want %v", got, "")
		}
		got = tm.Get("love", 10)
		if got != "high" {
			t.Errorf("got %v, want %v", got, "high")
		}
		got = tm.Get("love", 15)
		if got != "high" {
			t.Errorf("got %v, want %v", got, "high")
		}
		got = tm.Get("love", 20)
		if got != "low" {
			t.Errorf("got %v, want %v", got, "low")
		}
		got = tm.Get("love", 25)
		if got != "low" {
			t.Errorf("got %v, want %v", got, "low")
		}
	})
}
