package main

import "testing"

func TestExtractVersionItemprop(t *testing.T) {
	html := `<div itemprop="softwareVersion">8.9.10.616</div>`
	if got := extractVersion(html); got != "8.9.10.616" {
		t.Fatalf("got %q want 8.9.10.616", got)
	}
}

func TestExtractVersionItempropSingleQuote(t *testing.T) {
	html := `<div itemprop='softwareVersion'>2.0.1</div>`
	if got := extractVersion(html); got != "2.0.1" {
		t.Fatalf("got %q want 2.0.1", got)
	}
}

func TestExtractVersionBracketPattern(t *testing.T) {
	html := `garbage [[["9.0.50"]]] more garbage`
	if got := extractVersion(html); got != "9.0.50" {
		t.Fatalf("got %q want 9.0.50", got)
	}
}

func TestExtractVersionJSONPattern(t *testing.T) {
	html := `some text "version":"4.5.6-beta" more`
	if got := extractVersion(html); got != "4.5.6-beta" {
		t.Fatalf("got %q want 4.5.6-beta", got)
	}
}

func TestExtractVersionNoMatch(t *testing.T) {
	html := `<html><body>no version anywhere</body></html>`
	if got := extractVersion(html); got != "" {
		t.Fatalf("expected empty, got %q", got)
	}
}

func TestExtractVersionVariesWithDevice(t *testing.T) {
	html := `<div itemprop="softwareVersion">Varies with device</div>`
	if got := extractVersion(html); got != "Varies with device" {
		t.Fatalf("got %q", got)
	}
}

func TestExtractVersionTooLong(t *testing.T) {
	html := `"version":"this-is-a-suspiciously-long-version-string-that-must-be-rejected"`
	if got := extractVersion(html); got != "" {
		t.Fatalf("expected empty for overlong version, got %q", got)
	}
}

func TestValidPackage(t *testing.T) {
	cases := map[string]bool{
		"com.spotify.music":            true,
		"com.example.app":              true,
		"org.mozilla.firefox":          true,
		"me.diamondforge.tokn":         true,
		"a.b":                          true,
		"with_underscore.app":          true,
		"":                             false,
		"nodot":                        false,
		"com.bad/slash":                false,
		"com.bad space":                false,
		"com.bad-dash":                 false,
		"com.bad;injection":            false,
		"com.bad\"quote":               false,
	}
	for pkg, want := range cases {
		if got := validPackage(pkg); got != want {
			t.Errorf("validPackage(%q)=%v want %v", pkg, got, want)
		}
	}
}

func TestValidPackageTooLong(t *testing.T) {
	long := make([]byte, 256)
	for i := range long {
		long[i] = 'a'
	}
	long[127] = '.'
	if validPackage(string(long)) {
		t.Fatal("256-char package should be rejected")
	}
}

func TestCleanVersion(t *testing.T) {
	if got := cleanVersion("  1.2.3  "); got != "1.2.3" {
		t.Fatalf("got %q", got)
	}
	if got := cleanVersion(""); got != "" {
		t.Fatalf("got %q", got)
	}
	if got := cleanVersion("Varies with device"); got != "Varies with device" {
		t.Fatalf("got %q", got)
	}
}
