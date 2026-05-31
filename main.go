package main

import (
	"fmt"
	"log"
	"net/http"
	"strings"
)

var (
	cfg         *Config
	badgeCache  *svgCache
	cacheHeader string
)

func main() {
	c, err := loadConfig()
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	applyConfig(c)

	mux := http.NewServeMux()
	mux.HandleFunc("/badge", badgeHandler)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})
	mux.HandleFunc("/", rootHandler)

	handler := withLogging(mux)

	log.SetFlags(log.LstdFlags | log.Lmicroseconds)
	log.Printf("play-badge listening on %s (cache=%d bytes, ttl_ok=%s, ttl_err=%s, ttl_web=%s, upstream_timeout=%s, ip_logging=%v, quiet_healthz=%v)",
		cfg.ListenAddr, cfg.CacheSize, cfg.CacheTTLOK, cfg.CacheTTLErr, cfg.CacheTTLWeb, cfg.UpstreamTimeout, cfg.EnableIPLogging, cfg.QuietHealthz)
	if err := http.ListenAndServe(cfg.ListenAddr, handler); err != nil {
		log.Fatal(err)
	}
}

func applyConfig(c *Config) {
	cfg = c
	badgeCache = newCache(c.CacheSize)
	httpClient.Timeout = c.UpstreamTimeout
	userAgent = c.UserAgent
	cacheHeader = fmt.Sprintf("public, max-age=%d", int(c.CacheTTLWeb.Seconds()))
}

func badgeHandler(w http.ResponseWriter, r *http.Request) {
	pkg := strings.TrimSpace(r.URL.Query().Get("package"))

	w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
	w.Header().Set("Cache-Control", cacheHeader)

	if pkg == "" {
		w.Write([]byte(renderBadge("google play", "no package", colorErr)))
		return
	}

	if cached, ok := badgeCache.get(pkg); ok {
		w.Header().Set("X-Cache", "HIT")
		w.Write(cached)
		return
	}
	w.Header().Set("X-Cache", "MISS")

	var svg []byte
	ttl := cfg.CacheTTLOK

	version, err := fetchVersion(pkg)
	if err != nil {
		msg := "error"
		if strings.Contains(err.Error(), "not found") || strings.Contains(err.Error(), "invalid") {
			msg = "not found"
		}
		svg = []byte(renderBadge("google play", msg, colorErr))
		ttl = cfg.CacheTTLErr
	} else {
		svg = []byte(renderBadge("google play", "v"+strings.TrimPrefix(version, "v"), colorOK))
	}

	badgeCache.put(pkg, svg, ttl)
	w.Write(svg)
}

func rootHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte("play-badge - GET /badge?package=<package_name>\n"))
}
