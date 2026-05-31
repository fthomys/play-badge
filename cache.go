package main

import (
	"container/list"
	"sync"
	"time"
)

const (
	defaultCacheMaxBytes = 10 * 1024 * 1024
	defaultCacheTTLOK    = time.Hour
	defaultCacheTTLErr   = 5 * time.Minute
)

type cacheEntry struct {
	key     string
	svg     []byte
	expires time.Time
}

type svgCache struct {
	mu    sync.Mutex
	ll    *list.List
	idx   map[string]*list.Element
	bytes int
	max   int
	now   func() time.Time
}

func newCache(max int) *svgCache {
	return &svgCache{
		ll:  list.New(),
		idx: make(map[string]*list.Element),
		max: max,
		now: time.Now,
	}
}

func (c *svgCache) get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	el, ok := c.idx[key]
	if !ok {
		return nil, false
	}
	ent := el.Value.(*cacheEntry)
	if c.now().After(ent.expires) {
		c.removeElement(el)
		return nil, false
	}
	c.ll.MoveToFront(el)
	return ent.svg, true
}

func (c *svgCache) put(key string, svg []byte, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(svg) > c.max {
		return
	}
	if el, ok := c.idx[key]; ok {
		c.removeElement(el)
	}
	ent := &cacheEntry{
		key:     key,
		svg:     svg,
		expires: c.now().Add(ttl),
	}
	el := c.ll.PushFront(ent)
	c.idx[key] = el
	c.bytes += len(svg)
	for c.bytes > c.max {
		back := c.ll.Back()
		if back == nil {
			break
		}
		c.removeElement(back)
	}
}

func (c *svgCache) removeElement(el *list.Element) {
	ent := el.Value.(*cacheEntry)
	c.ll.Remove(el)
	delete(c.idx, ent.key)
	c.bytes -= len(ent.svg)
}
