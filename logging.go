package main

import (
	"log"
	"net/http"
	"time"
)

type responseRecorder struct {
	http.ResponseWriter
	status int
	bytes  int
	wrote  bool
}

func (r *responseRecorder) WriteHeader(code int) {
	if r.wrote {
		return
	}
	r.status = code
	r.wrote = true
	r.ResponseWriter.WriteHeader(code)
}

func (r *responseRecorder) Write(b []byte) (int, error) {
	if !r.wrote {
		r.status = http.StatusOK
		r.wrote = true
	}
	n, err := r.ResponseWriter.Write(b)
	r.bytes += n
	return n, err
}

func withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &responseRecorder{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(rec, r)

		if cfg != nil && cfg.QuietHealthz && r.URL.Path == "/healthz" {
			return
		}

		dur := time.Since(start)
		cache := rec.Header().Get("X-Cache")
		if cache == "" {
			cache = "-"
		}
		pkg := r.URL.Query().Get("package")
		if pkg == "" {
			pkg = "-"
		}

		ip := "-"
		if cfg == nil || cfg.EnableIPLogging {
			ip = clientIP(r)
		}

		log.Printf("%s %s %s pkg=%s status=%d bytes=%d cache=%s dur=%s ua=%q",
			ip,
			r.Method,
			r.URL.Path,
			pkg,
			rec.status,
			rec.bytes,
			cache,
			dur.Round(time.Microsecond),
			r.UserAgent(),
		)
	})
}

func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		for i := 0; i < len(xff); i++ {
			if xff[i] == ',' {
				return xff[:i]
			}
		}
		return xff
	}
	if rip := r.Header.Get("X-Real-IP"); rip != "" {
		return rip
	}
	return r.RemoteAddr
}
