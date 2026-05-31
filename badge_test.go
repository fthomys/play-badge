package main

import (
	"strings"
	"testing"
)

func TestRenderBadgeWellFormed(t *testing.T) {
	svg := renderBadge("google play", "v1.2.3", colorOK)
	if !strings.HasPrefix(svg, "<svg") {
		t.Fatalf("missing <svg prefix")
	}
	if !strings.HasSuffix(svg, "</svg>") {
		t.Fatalf("missing </svg> suffix")
	}
	if !strings.Contains(svg, "google play") {
		t.Fatal("label missing")
	}
	if !strings.Contains(svg, "v1.2.3") {
		t.Fatal("message missing")
	}
	if !strings.Contains(svg, colorLabel) {
		t.Fatal("label color missing")
	}
	if !strings.Contains(svg, colorOK) {
		t.Fatal("right color missing")
	}
}

func TestRenderBadgeErrorColor(t *testing.T) {
	svg := renderBadge("google play", "not found", colorErr)
	if !strings.Contains(svg, colorErr) {
		t.Fatal("error color missing")
	}
	if strings.Contains(svg, colorOK) {
		t.Fatal("ok color should not appear in error badge")
	}
}

func TestEscapeXML(t *testing.T) {
	cases := map[string]string{
		"a&b":   "a&amp;b",
		"a<b":   "a&lt;b",
		"a>b":   "a&gt;b",
		`a"b`:   "a&quot;b",
		"a'b":   "a&apos;b",
		"plain": "plain",
	}
	for in, want := range cases {
		if got := escapeXML(in); got != want {
			t.Errorf("escapeXML(%q)=%q want %q", in, got, want)
		}
	}
}

func TestRenderBadgeEscapesUserInput(t *testing.T) {
	svg := renderBadge("google play", `<script>"&'`, colorErr)
	if strings.Contains(svg, "<script>") {
		t.Fatal("raw <script> tag leaked into SVG")
	}
	if !strings.Contains(svg, "&lt;script&gt;") {
		t.Fatal("expected escaped script tag")
	}
}

func TestTextWidthMonotonic(t *testing.T) {
	short := textWidth("a")
	long := textWidth("aaaaaa")
	if long <= short {
		t.Fatalf("longer string should have wider text, got short=%d long=%d", short, long)
	}
}

func TestTextWidthNonZero(t *testing.T) {
	if textWidth("") != 0 {
		t.Fatal("empty string should be width 0")
	}
	if textWidth("x") <= 0 {
		t.Fatal("single char should have positive width")
	}
}
