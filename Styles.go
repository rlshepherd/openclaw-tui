package main

import "github.com/charmbracelet/lipgloss"

// btop-ish palette: dim borders, bright accents only on status glyphs.
var (
	colBorder = lipgloss.Color("8") // bright black (theme dim)
	colTitle  = lipgloss.Color("")  // terminal default foreground
	colDim    = lipgloss.Color("8") // bright black
	colMuted  = lipgloss.Color("8") // bright black
	colGhost  = lipgloss.Color("8") // bright black

	colOK   = lipgloss.Color("2") // theme green
	colWarn = lipgloss.Color("3") // theme yellow
	colErr  = lipgloss.Color("1") // theme red
	colInfo = lipgloss.Color("6") // theme cyan
)

// boxStyle: rounded border, title baked into the top edge.
// We render the title separately via lipgloss.JoinVertical so we can put it
// inline with the border (btop-style "─ Title ─").
var boxStyle = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder()).
	BorderForeground(colBorder).
	Padding(0, 1)

var titleStyle = lipgloss.NewStyle().
	Foreground(colTitle).
	Bold(true)

var dimStyle = lipgloss.NewStyle().Foreground(colDim)
var mutedStyle = lipgloss.NewStyle().Foreground(colMuted)
var ghostStyle = lipgloss.NewStyle().Foreground(colGhost).Italic(true)

var (
	okStyle   = lipgloss.NewStyle().Foreground(colOK).Bold(true)
	warnStyle = lipgloss.NewStyle().Foreground(colWarn).Bold(true)
	errStyle  = lipgloss.NewStyle().Foreground(colErr).Bold(true)
	infoStyle = lipgloss.NewStyle().Foreground(colInfo).Bold(true)
)

// statusGlyph picks a glyph + color based on a generic status string.
// Used for both task status and channel state.
func statusGlyph(s string) string {
	switch s {
	case "running":
		return infoStyle.Render("▶")
	case "queued":
		return warnStyle.Render("⏸")
	case "succeeded", "configured", "works", "ok":
		return okStyle.Render("✓")
	case "failed", "lost", "timed_out", "not_configured", "probe_failed":
		return errStyle.Render("✗")
	case "cancelled", "degraded":
		return warnStyle.Render("◌")
	default:
		return ghostStyle.Render("·")
	}
}

// colorStatus returns a colored status word for inline use.
func colorStatus(s string) string {
	switch s {
	case "running":
		return infoStyle.Render(s)
	case "queued":
		return warnStyle.Render(s)
	case "succeeded", "configured", "ok":
		return okStyle.Render(s)
	case "failed", "lost", "timed_out", "not_configured":
		return errStyle.Render(s)
	case "cancelled", "degraded":
		return warnStyle.Render(s)
	default:
		return dimStyle.Render(s)
	}
}
