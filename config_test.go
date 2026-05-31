package main

import (
	"testing"
	"time"
)

func TestParseSize(t *testing.T) {
	cases := []struct {
		in   string
		want int
	}{
		{"1024", 1024},
		{"1024B", 1024},
		{"10KB", 10 * 1024},
		{"10kb", 10 * 1024},
		{"  10MB  ", 10 * 1024 * 1024},
		{"1GB", 1024 * 1024 * 1024},
		{"0.5MB", 524288},
	}
	for _, c := range cases {
		got, err := parseSize(c.in)
		if err != nil {
			t.Errorf("parseSize(%q) err: %v", c.in, err)
			continue
		}
		if got != c.want {
			t.Errorf("parseSize(%q)=%d want %d", c.in, got, c.want)
		}
	}
}

func TestParseSizeErrors(t *testing.T) {
	for _, in := range []string{"", "abc", "-5MB", "0", "0MB"} {
		if _, err := parseSize(in); err == nil {
			t.Errorf("parseSize(%q) should error", in)
		}
	}
}

func TestLoadConfigDefaults(t *testing.T) {
	t.Setenv("LISTEN_ADDR", "")
	t.Setenv("ENABLE_IP_LOGGING", "")
	t.Setenv("QUIET_HEALTHZ", "")
	t.Setenv("CACHE_SIZE", "")
	t.Setenv("CACHE_TTL", "")
	t.Setenv("CACHE_TTL_ERR", "")
	t.Setenv("CACHE_TTL_WEB", "")
	t.Setenv("UPSTREAM_TIMEOUT", "")
	t.Setenv("USER_AGENT", "")

	c, err := loadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if c.ListenAddr != ":8080" {
		t.Errorf("ListenAddr=%q", c.ListenAddr)
	}
	if !c.EnableIPLogging {
		t.Error("EnableIPLogging should default true")
	}
	if c.QuietHealthz {
		t.Error("QuietHealthz should default false")
	}
	if c.CacheSize != defaultCacheMaxBytes {
		t.Errorf("CacheSize=%d", c.CacheSize)
	}
	if c.CacheTTLOK != defaultCacheTTLOK {
		t.Errorf("CacheTTLOK=%s", c.CacheTTLOK)
	}
	if c.CacheTTLErr != defaultCacheTTLErr {
		t.Errorf("CacheTTLErr=%s", c.CacheTTLErr)
	}
	if c.CacheTTLWeb != time.Hour {
		t.Errorf("CacheTTLWeb=%s", c.CacheTTLWeb)
	}
	if c.UpstreamTimeout != 10*time.Second {
		t.Errorf("UpstreamTimeout=%s", c.UpstreamTimeout)
	}
	if c.UserAgent != defaultUserAgent {
		t.Errorf("UserAgent=%s", c.UserAgent)
	}
}

func TestLoadConfigOverrides(t *testing.T) {
	t.Setenv("LISTEN_ADDR", ":9090")
	t.Setenv("ENABLE_IP_LOGGING", "false")
	t.Setenv("QUIET_HEALTHZ", "true")
	t.Setenv("CACHE_SIZE", "20MB")
	t.Setenv("CACHE_TTL", "2h")
	t.Setenv("CACHE_TTL_ERR", "30s")
	t.Setenv("CACHE_TTL_WEB", "15m")
	t.Setenv("UPSTREAM_TIMEOUT", "3s")
	t.Setenv("USER_AGENT", "custom/1.0")

	c, err := loadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if c.ListenAddr != ":9090" {
		t.Errorf("ListenAddr=%q", c.ListenAddr)
	}
	if c.EnableIPLogging {
		t.Error("EnableIPLogging should be false")
	}
	if !c.QuietHealthz {
		t.Error("QuietHealthz should be true")
	}
	if c.CacheSize != 20*1024*1024 {
		t.Errorf("CacheSize=%d", c.CacheSize)
	}
	if c.CacheTTLOK != 2*time.Hour {
		t.Errorf("CacheTTLOK=%s", c.CacheTTLOK)
	}
	if c.CacheTTLErr != 30*time.Second {
		t.Errorf("CacheTTLErr=%s", c.CacheTTLErr)
	}
	if c.CacheTTLWeb != 15*time.Minute {
		t.Errorf("CacheTTLWeb=%s", c.CacheTTLWeb)
	}
	if c.UpstreamTimeout != 3*time.Second {
		t.Errorf("UpstreamTimeout=%s", c.UpstreamTimeout)
	}
	if c.UserAgent != "custom/1.0" {
		t.Errorf("UserAgent=%s", c.UserAgent)
	}
}

func TestLoadConfigBadValues(t *testing.T) {
	cases := map[string]string{
		"ENABLE_IP_LOGGING": "maybe",
		"QUIET_HEALTHZ":     "kinda",
		"CACHE_SIZE":        "huge",
		"CACHE_TTL":         "forever",
		"CACHE_TTL_ERR":     "soon",
		"CACHE_TTL_WEB":     "later",
		"UPSTREAM_TIMEOUT":  "quick",
	}
	for k, v := range cases {
		t.Run(k, func(t *testing.T) {
			for key := range cases {
				t.Setenv(key, "")
			}
			t.Setenv(k, v)
			if _, err := loadConfig(); err == nil {
				t.Errorf("%s=%q should error", k, v)
			}
		})
	}
}

func TestApplyConfigSetsCacheHeader(t *testing.T) {
	c, _ := loadConfig()
	c.CacheTTLWeb = 90 * time.Minute
	applyConfig(c)
	if cacheHeader != "public, max-age=5400" {
		t.Fatalf("cacheHeader=%q", cacheHeader)
	}
}
