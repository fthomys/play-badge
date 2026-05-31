package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	ListenAddr      string
	EnableIPLogging bool
	QuietHealthz    bool
	CacheSize       int
	CacheTTLOK      time.Duration
	CacheTTLErr     time.Duration
	CacheTTLWeb     time.Duration
	UpstreamTimeout time.Duration
	UserAgent       string
}

const defaultUserAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/148.0.0.0 Safari/537.36"

func loadConfig() (*Config, error) {
	c := &Config{
		ListenAddr:      ":8080",
		EnableIPLogging: true,
		QuietHealthz:    false,
		CacheSize:       defaultCacheMaxBytes,
		CacheTTLOK:      defaultCacheTTLOK,
		CacheTTLErr:     defaultCacheTTLErr,
		CacheTTLWeb:     time.Hour,
		UpstreamTimeout: 10 * time.Second,
		UserAgent:       defaultUserAgent,
	}

	if v := os.Getenv("LISTEN_ADDR"); v != "" {
		c.ListenAddr = v
	}
	if v := os.Getenv("ENABLE_IP_LOGGING"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return nil, fmt.Errorf("ENABLE_IP_LOGGING: %w", err)
		}
		c.EnableIPLogging = b
	}
	if v := os.Getenv("QUIET_HEALTHZ"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return nil, fmt.Errorf("QUIET_HEALTHZ: %w", err)
		}
		c.QuietHealthz = b
	}
	if v := os.Getenv("CACHE_SIZE"); v != "" {
		n, err := parseSize(v)
		if err != nil {
			return nil, fmt.Errorf("CACHE_SIZE: %w", err)
		}
		c.CacheSize = n
	}
	if v := os.Getenv("CACHE_TTL"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return nil, fmt.Errorf("CACHE_TTL: %w", err)
		}
		c.CacheTTLOK = d
	}
	if v := os.Getenv("CACHE_TTL_ERR"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return nil, fmt.Errorf("CACHE_TTL_ERR: %w", err)
		}
		c.CacheTTLErr = d
	}
	if v := os.Getenv("CACHE_TTL_WEB"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return nil, fmt.Errorf("CACHE_TTL_WEB: %w", err)
		}
		c.CacheTTLWeb = d
	}
	if v := os.Getenv("UPSTREAM_TIMEOUT"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return nil, fmt.Errorf("UPSTREAM_TIMEOUT: %w", err)
		}
		c.UpstreamTimeout = d
	}
	if v := os.Getenv("USER_AGENT"); v != "" {
		c.UserAgent = v
	}

	return c, nil
}

func parseSize(s string) (int, error) {
	s = strings.TrimSpace(strings.ToUpper(s))
	if s == "" {
		return 0, fmt.Errorf("empty value")
	}

	mult := 1
	switch {
	case strings.HasSuffix(s, "GB"):
		mult = 1024 * 1024 * 1024
		s = strings.TrimSuffix(s, "GB")
	case strings.HasSuffix(s, "MB"):
		mult = 1024 * 1024
		s = strings.TrimSuffix(s, "MB")
	case strings.HasSuffix(s, "KB"):
		mult = 1024
		s = strings.TrimSuffix(s, "KB")
	case strings.HasSuffix(s, "B"):
		s = strings.TrimSuffix(s, "B")
	}

	s = strings.TrimSpace(s)
	n, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid number %q", s)
	}
	if n < 0 {
		return 0, fmt.Errorf("negative size")
	}
	result := int(n * float64(mult))
	if result == 0 {
		return 0, fmt.Errorf("size must be > 0")
	}
	return result, nil
}
