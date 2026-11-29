package cache

import (
	"sync"
	"time"
)

// Entry holds a cached value with an expiry.
type Entry struct {
	Value     any
	ExpiresAt time.Time
}

// Cache is a simple in-memory TTL cache with single-flight per key.
type Cache struct {
	mu       sync.Mutex
	entries  map[string]Entry
	inflight map[string]*call
}

type call struct {
	wg  sync.WaitGroup
	val any
	err error
}

// New creates an empty cache.
func New() *Cache {
	return &Cache{
		entries:  make(map[string]Entry),
		inflight: make(map[string]*call),
	}
}

// Get returns a cached value if present and not expired.
func (c *Cache) Get(key string) (any, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[key]
	if !ok {
		return nil, false
	}
	if time.Now().After(e.ExpiresAt) {
		delete(c.entries, key)
		return nil, false
	}
	return e.Value, true
}

// Set stores a value with the given TTL.
func (c *Cache) Set(key string, value any, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[key] = Entry{Value: value, ExpiresAt: time.Now().Add(ttl)}
}

// Delete removes a key.
func (c *Cache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.entries, key)
}

// Do runs fn once per key while concurrent callers wait for the same result.
// On success the result is cached for ttl. Errors are not cached.
func (c *Cache) Do(key string, ttl time.Duration, fn func() (any, error)) (any, error) {
	if v, ok := c.Get(key); ok {
		return v, nil
	}

	c.mu.Lock()
	if v, ok := c.entries[key]; ok && time.Now().Before(v.ExpiresAt) {
		c.mu.Unlock()
		return v.Value, nil
	}
	if call, ok := c.inflight[key]; ok {
		c.mu.Unlock()
		call.wg.Wait()
		return call.val, call.err
	}
	call := &call{}
	call.wg.Add(1)
	c.inflight[key] = call
	c.mu.Unlock()

	val, err := fn()
	call.val = val
	call.err = err
	call.wg.Done()

	c.mu.Lock()
	delete(c.inflight, key)
	if err == nil {
		c.entries[key] = Entry{Value: val, ExpiresAt: time.Now().Add(ttl)}
	}
	c.mu.Unlock()

	return val, err
}
