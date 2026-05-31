package main

import (
	"testing"
	"time"
)

func newTestCache(max int) (*svgCache, *time.Time) {
	c := newCache(max)
	now := time.Unix(1_700_000_000, 0)
	c.now = func() time.Time { return now }
	return c, &now
}

func TestCacheGetPut(t *testing.T) {
	c, _ := newTestCache(1 << 20)
	c.put("a", []byte("hello"), time.Hour)

	got, ok := c.get("a")
	if !ok {
		t.Fatal("expected hit")
	}
	if string(got) != "hello" {
		t.Fatalf("got %q want hello", got)
	}
}

func TestCacheMiss(t *testing.T) {
	c, _ := newTestCache(1 << 20)
	if _, ok := c.get("nope"); ok {
		t.Fatal("expected miss")
	}
}

func TestCacheExpiry(t *testing.T) {
	c, now := newTestCache(1 << 20)
	c.put("a", []byte("v"), 10*time.Second)

	*now = now.Add(5 * time.Second)
	if _, ok := c.get("a"); !ok {
		t.Fatal("expected hit before TTL")
	}

	*now = now.Add(10 * time.Second)
	if _, ok := c.get("a"); ok {
		t.Fatal("expected miss after TTL")
	}
	if c.bytes != 0 {
		t.Fatalf("expired entry should be evicted, bytes=%d", c.bytes)
	}
}

func TestCacheReplaceKey(t *testing.T) {
	c, _ := newTestCache(1 << 20)
	c.put("a", []byte("first"), time.Hour)
	c.put("a", []byte("second-longer"), time.Hour)

	got, ok := c.get("a")
	if !ok || string(got) != "second-longer" {
		t.Fatalf("got %q ok=%v", got, ok)
	}
	if c.bytes != len("second-longer") {
		t.Fatalf("bytes accounting wrong: %d", c.bytes)
	}
	if c.ll.Len() != 1 {
		t.Fatalf("list should have 1 entry, got %d", c.ll.Len())
	}
}

func TestCacheLRUEviction(t *testing.T) {
	c, _ := newTestCache(30)
	c.put("a", []byte("0123456789"), time.Hour)
	c.put("b", []byte("0123456789"), time.Hour)
	c.put("c", []byte("0123456789"), time.Hour)

	c.put("d", []byte("0123456789"), time.Hour)

	if _, ok := c.get("a"); ok {
		t.Fatal("a should have been evicted as LRU")
	}
	if _, ok := c.get("b"); !ok {
		t.Fatal("b should still be present")
	}
	if _, ok := c.get("c"); !ok {
		t.Fatal("c should still be present")
	}
	if _, ok := c.get("d"); !ok {
		t.Fatal("d was just inserted, should be present")
	}
}

func TestCacheRejectOversized(t *testing.T) {
	c, _ := newTestCache(10)
	c.put("big", []byte("this is way too large"), time.Hour)
	if _, ok := c.get("big"); ok {
		t.Fatal("oversized entry should not be cached")
	}
	if c.bytes != 0 {
		t.Fatalf("bytes should be 0, got %d", c.bytes)
	}
}

func TestCacheMoveToFrontOnGet(t *testing.T) {
	c, _ := newTestCache(30)
	c.put("a", []byte("0123456789"), time.Hour)
	c.put("b", []byte("0123456789"), time.Hour)
	c.put("c", []byte("0123456789"), time.Hour)

	c.get("a")

	c.put("d", []byte("0123456789"), time.Hour)

	if _, ok := c.get("b"); ok {
		t.Fatal("b should have been evicted, was least recently used")
	}
	if _, ok := c.get("a"); !ok {
		t.Fatal("a was promoted via get, should survive")
	}
}
