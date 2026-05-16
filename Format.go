package main

import (
	"fmt"
	"time"
)

// truncate trims a string to width, ellipsizing if needed.
// Operates on runes, not bytes, to handle unicode correctly.
func truncate(s string, width int) string {
	if width <= 0 {
		return ""
	}
	r := []rune(s)
	if len(r) <= width {
		return s
	}
	if width == 1 {
		return "…"
	}
	return string(r[:width-1]) + "…"
}

// formatTokens: 10078 -> "10.1k", 900 -> "900", 1_500_000 -> "1.5M"
func formatTokens(n int) string {
	switch {
	case n >= 1_000_000:
		return fmt.Sprintf("%.1fM", float64(n)/1_000_000)
	case n >= 10_000:
		return fmt.Sprintf("%.1fk", float64(n)/1000)
	case n >= 1000:
		return fmt.Sprintf("%.2fk", float64(n)/1000)
	default:
		return fmt.Sprintf("%d", n)
	}
}

// formatPct: 1.07 -> "1.1%", 50.0 -> "50%"
// Style note: pct gets colored at render time, not here.
func formatPct(p float64) string {
	if p >= 10 {
		return fmt.Sprintf("%.0f%%", p)
	}
	return fmt.Sprintf("%.1f%%", p)
}

// formatAge: given a unix ms timestamp, return a short "12s" / "4m" / "2h" / "3d".
func formatAge(unixMs int64) string {
	if unixMs == 0 {
		return "—"
	}
	t := time.UnixMilli(unixMs)
	d := time.Since(t)
	switch {
	case d < time.Second:
		return "now"
	case d < time.Minute:
		return fmt.Sprintf("%ds", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	default:
		return fmt.Sprintf("%dd", int(d.Hours()/24))
	}
}
