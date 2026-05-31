package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestResponseRecorderCapturesStatus(t *testing.T) {
	w := httptest.NewRecorder()
	rec := &responseRecorder{ResponseWriter: w, status: http.StatusOK}

	rec.WriteHeader(http.StatusTeapot)
	if rec.status != http.StatusTeapot {
		t.Fatalf("got %d want %d", rec.status, http.StatusTeapot)
	}
}

func TestResponseRecorderCapturesBytes(t *testing.T) {
	w := httptest.NewRecorder()
	rec := &responseRecorder{ResponseWriter: w, status: http.StatusOK}

	n, err := rec.Write([]byte("hello"))
	if err != nil {
		t.Fatal(err)
	}
	if n != 5 {
		t.Fatalf("wrote %d want 5", n)
	}
	if rec.bytes != 5 {
		t.Fatalf("bytes=%d want 5", rec.bytes)
	}
}

func TestResponseRecorderImplicitStatus(t *testing.T) {
	w := httptest.NewRecorder()
	rec := &responseRecorder{ResponseWriter: w}

	rec.Write([]byte("no header first"))
	if rec.status != http.StatusOK {
		t.Fatalf("implicit Write should set status 200, got %d", rec.status)
	}
}

func TestResponseRecorderIgnoresDuplicateWriteHeader(t *testing.T) {
	w := httptest.NewRecorder()
	rec := &responseRecorder{ResponseWriter: w, status: http.StatusOK}

	rec.WriteHeader(http.StatusCreated)
	rec.WriteHeader(http.StatusInternalServerError)
	if rec.status != http.StatusCreated {
		t.Fatalf("duplicate WriteHeader should not overwrite, got %d", rec.status)
	}
}

func TestClientIPXForwardedFor(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "10.0.0.1:1234"
	r.Header.Set("X-Forwarded-For", "203.0.113.5, 10.0.0.2")
	if got := clientIP(r); got != "203.0.113.5" {
		t.Fatalf("got %q want first XFF value", got)
	}
}

func TestClientIPXRealIP(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "10.0.0.1:1234"
	r.Header.Set("X-Real-IP", "198.51.100.7")
	if got := clientIP(r); got != "198.51.100.7" {
		t.Fatalf("got %q", got)
	}
}

func TestClientIPFallbackRemoteAddr(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "10.0.0.1:1234"
	if got := clientIP(r); got != "10.0.0.1:1234" {
		t.Fatalf("got %q", got)
	}
}

func TestWithLoggingPassesThrough(t *testing.T) {
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Test", "yes")
		w.WriteHeader(http.StatusAccepted)
		w.Write([]byte("body"))
	})

	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/whatever", nil)
	withLogging(inner).ServeHTTP(w, r)

	if w.Code != http.StatusAccepted {
		t.Fatalf("status not propagated, got %d", w.Code)
	}
	if w.Body.String() != "body" {
		t.Fatalf("body not propagated, got %q", w.Body.String())
	}
	if w.Header().Get("X-Test") != "yes" {
		t.Fatal("headers not propagated")
	}
}
