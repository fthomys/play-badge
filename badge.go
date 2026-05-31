package main

import (
	"fmt"
	"strings"
)

const (
	colorLabel = "#555"
	colorOK    = "#4c1"
	colorErr   = "#e05d44"
)

func renderBadge(label, message, rightColor string) string {
	labelW := textWidth(label) + 10
	msgW := textWidth(message) + 10
	totalW := labelW + msgW

	labelTextX := float64(labelW) / 2
	msgTextX := float64(labelW) + float64(msgW)/2

	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="20" role="img" aria-label="%s: %s">
<title>%s: %s</title>
<linearGradient id="s" x2="0" y2="100%%">
<stop offset="0" stop-color="#bbb" stop-opacity=".1"/>
<stop offset="1" stop-opacity=".1"/>
</linearGradient>
<clipPath id="r"><rect width="%d" height="20" rx="3" fill="#fff"/></clipPath>
<g clip-path="url(#r)">
<rect width="%d" height="20" fill="%s"/>
<rect x="%d" width="%d" height="20" fill="%s"/>
<rect width="%d" height="20" fill="url(#s)"/>
</g>
<g fill="#fff" text-anchor="middle" font-family="Verdana,Geneva,DejaVu Sans,sans-serif" text-rendering="geometricPrecision" font-size="110">
<text aria-hidden="true" x="%.1f" y="150" fill="#010101" fill-opacity=".3" transform="scale(.1)" textLength="%d">%s</text>
<text x="%.1f" y="140" transform="scale(.1)" fill="#fff" textLength="%d">%s</text>
<text aria-hidden="true" x="%.1f" y="150" fill="#010101" fill-opacity=".3" transform="scale(.1)" textLength="%d">%s</text>
<text x="%.1f" y="140" transform="scale(.1)" fill="#fff" textLength="%d">%s</text>
</g>
</svg>`,
		totalW, escapeXML(label), escapeXML(message),
		escapeXML(label), escapeXML(message),
		totalW,
		labelW, colorLabel,
		labelW, msgW, rightColor,
		totalW,
		labelTextX*10, textWidth(label)*10, escapeXML(label),
		labelTextX*10, textWidth(label)*10, escapeXML(label),
		msgTextX*10, textWidth(message)*10, escapeXML(message),
		msgTextX*10, textWidth(message)*10, escapeXML(message),
	)
}

func textWidth(s string) int {
	w := 0
	for _, r := range s {
		w += charWidth(r)
	}
	return (w + 5) / 10
}

func charWidth(r rune) int {
	switch {
	case r == ' ':
		return 55
	case r == '.' || r == ',' || r == ':' || r == ';' || r == '|' || r == 'i' || r == 'l' || r == 'I':
		return 35
	case r == 'j' || r == 'f' || r == 't' || r == 'r':
		return 50
	case r == 'W' || r == 'M' || r == 'm' || r == 'w':
		return 100
	case r >= 'A' && r <= 'Z':
		return 80
	case r >= 'a' && r <= 'z':
		return 65
	case r >= '0' && r <= '9':
		return 70
	default:
		return 70
	}
}

func escapeXML(s string) string {
	r := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		"\"", "&quot;",
		"'", "&apos;",
	)
	return r.Replace(s)
}
