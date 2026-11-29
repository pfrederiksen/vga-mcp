package cache

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestCacheDoSingleFlight(t *testing.T) {
	c := New()
	var calls atomic.Int32
	done := make(chan struct{})
	go func() {
		_, _ = c.Do("k", time.Minute, func() (any, error) {
			calls.Add(1)
			time.Sleep(50 * time.Millisecond)
			return "v", nil
		})
		close(done)
	}()
	time.Sleep(10 * time.Millisecond)
	v, err := c.Do("k", time.Minute, func() (any, error) {
		calls.Add(1)
		return "other", nil
	})
	if err != nil {
		t.Fatal(err)
	}
	<-done
	if v != "v" {
		t.Fatalf("got %v", v)
	}
	if calls.Load() != 1 {
		t.Fatalf("calls=%d", calls.Load())
	}
}

func TestCacheExpiry(t *testing.T) {
	c := New()
	c.Set("a", 1, 10*time.Millisecond)
	if _, ok := c.Get("a"); !ok {
		t.Fatal("expected hit")
	}
	time.Sleep(20 * time.Millisecond)
	if _, ok := c.Get("a"); ok {
		t.Fatal("expected miss")
	}
}
