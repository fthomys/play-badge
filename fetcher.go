package main

import (
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

var (
	itempropRe = regexp.MustCompile(`itemprop=["']softwareVersion["'][^>]*>\s*([^<\s][^<]*?)\s*<`)
	bracketRe  = regexp.MustCompile(`\[\[\[\"([0-9][0-9A-Za-z\.\-_+]*)\"\]\]`)
	versionRe  = regexp.MustCompile(`"version"\s*:\s*"([0-9][0-9A-Za-z\.\-_+]*)"`)
)

var httpClient = &http.Client{
	Timeout: 10 * time.Second,
}

var userAgent = defaultUserAgent

func fetchVersion(pkg string) (string, error) {
	if !validPackage(pkg) {
		return "", fmt.Errorf("invalid package name")
	}

	url := fmt.Sprintf("https://play.google.com/store/apps/details?id=%s&hl=en&gl=US", pkg)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")

	resp, err := httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return "", fmt.Errorf("not found")
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return "", err
	}
	html := string(body)

	if v := extractVersion(html); v != "" {
		return v, nil
	}
	return "", fmt.Errorf("version not found")
}

func extractVersion(html string) string {
	if m := itempropRe.FindStringSubmatch(html); len(m) == 2 {
		if v := cleanVersion(m[1]); v != "" {
			return v
		}
	}
	if m := versionRe.FindStringSubmatch(html); len(m) == 2 {
		if v := cleanVersion(m[1]); v != "" {
			return v
		}
	}
	if m := bracketRe.FindStringSubmatch(html); len(m) == 2 {
		if v := cleanVersion(m[1]); v != "" {
			return v
		}
	}
	return ""
}

func cleanVersion(s string) string {
	s = strings.TrimSpace(s)
	if s == "" || strings.EqualFold(s, "Varies with device") {
		return s
	}
	if len(s) > 40 {
		return ""
	}
	return s
}

func validPackage(pkg string) bool {
	if pkg == "" || len(pkg) > 255 {
		return false
	}
	for _, r := range pkg {
		switch {
		case r >= 'a' && r <= 'z':
		case r >= 'A' && r <= 'Z':
		case r >= '0' && r <= '9':
		case r == '.' || r == '_':
		default:
			return false
		}
	}
	return strings.Contains(pkg, ".")
}
