package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	c, err := loadConfig()
	if err != nil {
		panic(err)
	}
	applyConfig(c)
	os.Exit(m.Run())
}

func TestBadgeHandlerMissingPackage(t *testing.T) {
	badgeCache = newCache(defaultCacheMaxBytes)

	r := httptest.NewRequest("GET", "/badge", nil)
	w := httptest.NewRecorder()
	badgeHandler(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("status %d", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); !strings.HasPrefix(ct, "image/svg+xml") {
		t.Fatalf("content-type %q", ct)
	}
	body := w.Body.String()
	if !strings.Contains(body, "no package") {
		t.Fatalf("expected 'no package' badge, got %s", body)
	}
	if !strings.Contains(body, colorErr) {
		t.Fatal("expected error color")
	}
}

func TestBadgeHandlerCacheHit(t *testing.T) {
	badgeCache = newCache(defaultCacheMaxBytes)
	badgeCache.put("com.cached.app", []byte("<svg>cached</svg>"), defaultCacheTTLOK)

	r := httptest.NewRequest("GET", "/badge?package=com.cached.app", nil)
	w := httptest.NewRecorder()
	badgeHandler(w, r)

	if w.Header().Get("X-Cache") != "HIT" {
		t.Fatalf("expected X-Cache HIT, got %q", w.Header().Get("X-Cache"))
	}
	if w.Body.String() != "<svg>cached</svg>" {
		t.Fatalf("cached body not returned, got %s", w.Body.String())
	}
	if w.Header().Get("Cache-Control") == "" {
		t.Fatal("Cache-Control header missing")
	}
}

func TestBadgeHandlerInvalidPackage(t *testing.T) {
	badgeCache = newCache(defaultCacheMaxBytes)

	r := httptest.NewRequest("GET", "/badge?package=not_a_pkg", nil)
	w := httptest.NewRecorder()
	badgeHandler(w, r)

	body := w.Body.String()
	if !strings.Contains(body, "not found") {
		t.Fatalf("expected 'not found' badge for invalid package, got %s", body)
	}
}

func TestRootHandler(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()
	rootHandler(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("status %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "play-badge") {
		t.Fatal("root body missing")
	}
}

func TestRootHandler404(t *testing.T) {
	r := httptest.NewRequest("GET", "/random", nil)
	w := httptest.NewRecorder()
	rootHandler(w, r)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}
