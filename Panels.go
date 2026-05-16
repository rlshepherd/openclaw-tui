package main

import (
	"fmt"
	"sort"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// renderBox wraps content in a rounded border with a btop-style inline title:
//   ╭─ Title ──────────────╮
//   │ content              │
//   ╰──────────────────────╯
// width is the total outer width including borders.
func renderBox(title, content string, width int) string {
	// Build the box with content first
	body := boxStyle.Width(width - 2).Render(content)
	// Now splice the title into the top border by overwriting characters.
	// Lipgloss doesn't natively support inline titles, so we render then patch.
	lines := strings.Split(body, "\n")
	if len(lines) == 0 {
		return body
	}
	top := lines[0]
	titleText := " " + titleStyle.Render(title) + " "
	// Visual width of titleText. Lipgloss helper handles ANSI.
	titleWidth := lipgloss.Width(titleText)
	if titleWidth+4 >= lipgloss.Width(top) {
		// box too narrow to host a title; leave it alone
		return body
	}
	// Splice: keep first 2 runes of top (╭─), then title, then the rest of the border.
	topRunes := []rune(stripAnsi(top))
	// Find positions of border chars. We'll just rebuild: corner + dash + title + dashes + corner.
	leftCorner := string(topRunes[0])
	rightCorner := string(topRunes[len(topRunes)-1])
	dashCount := len(topRunes) - 2 - titleWidth - 1 // -1 for the leading dash before title
	if dashCount < 1 {
		dashCount = 1
	}
	borderColor := lipgloss.NewStyle().Foreground(colBorder)
	newTop := borderColor.Render(leftCorner+"─") + titleText + borderColor.Render(strings.Repeat("─", dashCount)+rightCorner)
	lines[0] = newTop
	return strings.Join(lines, "\n")
}

// stripAnsi removes ANSI escapes so we can count visual runes in a border line.
// Lipgloss adds color to borders; we need the raw chars to splice.
func stripAnsi(s string) string {
	var b strings.Builder
	inEsc := false
	for _, r := range s {
		if r == 0x1b {
			inEsc = true
			continue
		}
		if inEsc {
			if r == 'm' {
				inEsc = false
			}
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// ---------- gateway (health) ----------

func renderGatewayLine(h healthStatus, err error, width int) string {
	if err != nil {
		return renderBox("Gateway", errStyle.Render("✗ ")+dimStyle.Render(truncate(err.Error(), width-12)), width)
	}
	var glyph, state string
	switch {
	case !h.OK:
		glyph = errStyle.Render("●")
		state = errStyle.Render("unreachable")
	case h.EventLoop.Degraded:
		glyph = warnStyle.Render("●")
		state = warnStyle.Render("degraded")
	default:
		glyph = okStyle.Render("●")
		state = okStyle.Render("ok")
	}
	target := h.DefaultAgentID
	if target == "" {
		target = "—"
	}
	// Secondary info: event-loop reasons when degraded, plugin/channel summary otherwise.
	var info string
	if h.EventLoop.Degraded && len(h.EventLoop.Reasons) > 0 {
		info = mutedStyle.Render(strings.Join(h.EventLoop.Reasons, ", "))
	} else {
		info = mutedStyle.Render(fmt.Sprintf("%d plugins · %d channels",
			len(h.Plugins.Loaded), len(h.ChannelOrder)))
	}
	warns := ""
	if n := len(h.Plugins.Errors); n > 0 {
		warns = "  " + warnStyle.Render(fmt.Sprintf("⚠ %d", n))
	}
	line := fmt.Sprintf("%s %s  %s  %s%s",
		glyph,
		dimStyle.Render(target),
		state,
		info,
		warns,
	)
	return renderBox("Gateway", line, width)
}

// ---------- channels ----------

func renderChannelsLine(c channelsStatus, err error, width int) string {
	if err != nil {
		return renderBox("Channels", errStyle.Render("✗ ")+dimStyle.Render(truncate(err.Error(), width-12)), width)
	}
	// Derive a single state per channel: take the worst of channel-level and any
	// per-account states. Drives the colored glyph via statusGlyph().
	worst := func(a, b string) string {
		rank := map[string]int{"configured": 0, "ok": 0, "degraded": 1, "unknown": 2, "not_configured": 3, "failed": 3}
		if rank[b] > rank[a] {
			return b
		}
		return a
	}
	deriveState := func(configured, running bool, lastError any) string {
		switch {
		case !configured:
			return "not_configured"
		case lastError != nil:
			return "failed"
		case !running:
			return "degraded"
		default:
			return "configured"
		}
	}

	// Use channelOrder if present so the display order is deterministic;
	// fall back to map keys (Go's iteration order is random but stable per run).
	order := c.ChannelOrder
	if len(order) == 0 {
		for name := range c.Channels {
			order = append(order, name)
		}
	}
	if len(order) == 0 {
		return renderBox("Channels", ghostStyle.Render("none configured"), width)
	}

	parts := make([]string, 0, len(order))
	for _, name := range order {
		ch := c.Channels[name]
		state := deriveState(ch.Configured, ch.Running, ch.LastError)
		for _, a := range c.ChannelAccounts[name] {
			state = worst(state, deriveState(a.Configured, a.Running, a.LastError))
		}
		parts = append(parts, fmt.Sprintf("%s %s", statusGlyph(state), dimStyle.Render(name)))
	}
	line := strings.Join(parts, "  ")
	// If too wide, truncate channels list with an overflow indicator.
	if lipgloss.Width(line) > width-4 {
		// drop from the end until it fits
		for len(parts) > 1 && lipgloss.Width(strings.Join(parts, "  ")+"  "+ghostStyle.Render("…")) > width-4 {
			parts = parts[:len(parts)-1]
		}
		line = strings.Join(parts, "  ") + "  " + ghostStyle.Render("…")
	}
	return renderBox("Channels", line, width)
}

// ---------- sessions ----------

func renderSessionsBox(s sessionsResponse, err error, width, height int) string {
	title := fmt.Sprintf("Sessions (%d)", s.Count)
	if err != nil {
		return renderBox(title, errStyle.Render("✗ ")+dimStyle.Render(truncate(err.Error(), width-12)), width)
	}
	if len(s.Sessions) == 0 {
		return renderBox(title, ghostStyle.Render("no sessions"), width)
	}
	// Sort newest first by updatedAt.
	sorted := make([]session, len(s.Sessions))
	copy(sorted, s.Sessions)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].UpdatedAt > sorted[j].UpdatedAt })

	// height is total box height including borders; inner usable rows = height - 2.
	// We reserve 1 row for the header.
	innerRows := height - 2
	if innerRows < 2 {
		innerRows = 2
	}
	maxRows := innerRows - 1 // minus header
	overflow := 0
	if len(sorted) > maxRows {
		overflow = len(sorted) - maxRows
		sorted = sorted[:maxRows]
	}

	// Column widths. Inner width = width - 4 (2 border + 2 padding).
	inner := width - 4
	// AGENT 6, MODEL 18, TOK 6, CTX% 5, gaps 3*2=6. Remainder → KEY.
	colAgent := 6
	colModel := 18
	colTok := 7
	colPct := 5
	gaps := 2 * 4 // four 2-space gaps
	colKey := inner - colAgent - colModel - colTok - colPct - gaps
	if colKey < 8 {
		colKey = 8
	}

	header := lipgloss.NewStyle().Foreground(colMuted).Render(
		fmt.Sprintf("%-*s  %-*s  %-*s  %*s  %*s",
			colAgent, "AGENT",
			colKey, "KEY",
			colModel, "MODEL",
			colTok, "TOK",
			colPct, "CTX%",
		),
	)
	rows := []string{header}
	for _, se := range sorted {
		shortKey := shortenSessionKey(se.Key)
		pct := 0.0
		if se.ContextTokens > 0 {
			pct = float64(se.TotalTokens) / float64(se.ContextTokens) * 100
		}
		row := fmt.Sprintf("%-*s  %-*s  %-*s  %*s  %*s",
			colAgent, truncate(se.AgentID, colAgent),
			colKey, truncate(shortKey, colKey),
			colModel, truncate(se.Model, colModel),
			colTok, formatTokens(se.TotalTokens),
			colPct, formatPct(pct),
		)
		rows = append(rows, row)
	}
	if overflow > 0 {
		rows = append(rows, ghostStyle.Render(fmt.Sprintf("… +%d more", overflow)))
	}
	return renderBox(title, strings.Join(rows, "\n"), width)
}

// ---------- usage ----------

func renderUsageBox(u usageResponse, err error, width int) string {
	if err != nil {
		return renderBox("Usage", errStyle.Render("✗ ")+dimStyle.Render(truncate(err.Error(), width-12)), width)
	}
	eu := u.ExtraUsage
	if eu == nil {
		return renderBox("Usage", ghostStyle.Render("no extra usage data"), width)
	}
	if !eu.IsEnabled {
		reason := "extra usage disabled"
		if eu.DisabledReason != nil && *eu.DisabledReason != "" {
			reason += ": " + *eu.DisabledReason
		}
		return renderBox("Usage", ghostStyle.Render(reason), width)
	}

	used := eu.UsedCredits / 100  // cents → dollars
	limit := eu.MonthlyLimit / 100
	pct := eu.Utilization
	cur := eu.Currency
	if cur == "" {
		cur = "USD"
	}

	const barWidth = 20
	filled := int(pct / 100 * barWidth)
	if filled > barWidth {
		filled = barWidth
	}
	bar := strings.Repeat("█", filled) + strings.Repeat("░", barWidth-filled)
	var barStyled string
	switch {
	case pct >= 90:
		barStyled = errStyle.Render(bar)
	case pct >= 70:
		barStyled = warnStyle.Render(bar)
	default:
		barStyled = okStyle.Render(bar)
	}

	dollars := dimStyle.Render(fmt.Sprintf("$%.2f / $%.2f %s", used, limit, cur))
	pctStr := mutedStyle.Render(formatPct(pct))
	line := fmt.Sprintf("%s  %s  %s", barStyled, pctStr, dollars)
	return renderBox("Usage", line, width)
}

// shortenSessionKey: "agent:main:line:direct:u924e49..." → "line:direct:u924e…"
// We drop the leading "agent:<agentId>:" since AgentID is its own column.
func shortenSessionKey(k string) string {
	parts := strings.Split(k, ":")
	if len(parts) >= 3 && parts[0] == "agent" {
		parts = parts[2:]
	}
	// Truncate trailing user id if very long
	if len(parts) > 0 {
		last := parts[len(parts)-1]
		if len(last) > 8 {
			parts[len(parts)-1] = last[:6] + "…"
		}
	}
	return strings.Join(parts, ":")
}

// ---------- tasks ----------

func renderTasksBox(t tasksResponse, err error, width, height int) string {
	title := fmt.Sprintf("Tasks (%d)", len(t.Tasks))
	if err != nil {
		return renderBox(title, errStyle.Render("✗ ")+dimStyle.Render(truncate(err.Error(), width-12)), width)
	}
	if len(t.Tasks) == 0 {
		return renderBox(title, ghostStyle.Render("no tasks"), width)
	}

	// Sort: running > queued > others, then newest first by UpdatedAt.
	statusRank := map[string]int{
		"running": 0, "queued": 1, "failed": 2, "lost": 2, "timed_out": 2,
		"succeeded": 3, "cancelled": 4,
	}
	sorted := make([]task, len(t.Tasks))
	copy(sorted, t.Tasks)
	sort.Slice(sorted, func(i, j int) bool {
		ri := statusRank[sorted[i].Status]
		rj := statusRank[sorted[j].Status]
		if ri != rj {
			return ri < rj
		}
		return sorted[i].UpdatedAt > sorted[j].UpdatedAt
	})

	innerRows := height - 2
	if innerRows < 1 {
		innerRows = 1
	}
	maxRows := innerRows
	overflow := 0
	if len(sorted) > maxRows {
		overflow = len(sorted) - maxRows + 1 // -1 because the last row becomes "...+N more"
		sorted = sorted[:maxRows-1]
	}

	inner := width - 4
	// glyph(1) + status(9) + runtime(8) + name(*) + age(7), gaps 2*4=8
	colStatus := 9
	colRuntime := 8
	colAge := 7
	gaps := 2 * 4
	colName := inner - 1 - colStatus - colRuntime - colAge - gaps
	if colName < 8 {
		colName = 8
	}

	rows := []string{}
	for _, ts := range sorted {
		name := ts.Name
		if name == "" {
			name = ts.ID
		}
		age := formatAge(ts.UpdatedAt)
		row := fmt.Sprintf("%s %-*s  %-*s  %-*s  %*s",
			statusGlyph(ts.Status),
			colStatus, colorStatus(ts.Status),
			colRuntime, truncate(ts.Runtime, colRuntime),
			colName, truncate(name, colName),
			colAge, mutedStyle.Render(age),
		)
		rows = append(rows, row)
	}
	if overflow > 0 {
		rows = append(rows, ghostStyle.Render(fmt.Sprintf("… +%d more", overflow)))
	}
	return renderBox(title, strings.Join(rows, "\n"), width)
}
