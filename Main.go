package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ---- messages ----

type healthMsg struct {
	data healthStatus
	err  error
}
type channelsMsg struct {
	data channelsStatus
	err  error
}
type sessionsMsg struct {
	data sessionsResponse
	err  error
}
type tasksMsg struct {
	data tasksResponse
	err  error
}
type usageMsg struct {
	data usageResponse
	err  error
}

// ---- commands ----

func cmdHealth() tea.Msg {
	d, err := fetchHealth()
	return healthMsg{d, err}
}
func cmdChannels() tea.Msg {
	d, err := fetchChannels()
	return channelsMsg{d, err}
}
func cmdSessions() tea.Msg {
	d, err := fetchSessions()
	return sessionsMsg{d, err}
}
func cmdTasks() tea.Msg {
	d, err := fetchTasks()
	return tasksMsg{d, err}
}
func cmdUsage() tea.Msg {
	d, err := fetchUsage()
	return usageMsg{d, err}
}

// ---- model ----

type model struct {
	width, height int

	health healthStatus
	hErr   error
	hSeen  bool

	channels channelsStatus
	chErr    error
	chSeen   bool

	sessions sessionsResponse
	seErr    error
	seSeen   bool

	tasks  tasksResponse
	tkErr  error
	tkSeen bool

	usage  usageResponse
	uErr   error
	uSeen  bool

	lastRefresh time.Time
}

func (m model) Init() tea.Cmd {
	// One-shot fetch on startup. No tick loop — refresh is manual via 'r'.
	return tea.Batch(
		cmdHealth,
		cmdChannels,
		cmdSessions,
		cmdTasks,
		cmdUsage,
	)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c", "esc":
			return m, tea.Quit
		case "r":
			// Manual refresh of everything.
			return m, tea.Batch(cmdHealth, cmdChannels, cmdSessions, cmdTasks, cmdUsage)
		}

	case healthMsg:
		m.health, m.hErr, m.hSeen = msg.data, msg.err, true
		m.lastRefresh = time.Now()
	case channelsMsg:
		m.channels, m.chErr, m.chSeen = msg.data, msg.err, true
		m.lastRefresh = time.Now()
	case sessionsMsg:
		m.sessions, m.seErr, m.seSeen = msg.data, msg.err, true
		m.lastRefresh = time.Now()
	case tasksMsg:
		m.tasks, m.tkErr, m.tkSeen = msg.data, msg.err, true
		m.lastRefresh = time.Now()
	case usageMsg:
		m.usage, m.uErr, m.uSeen = msg.data, msg.err, true
	}
	return m, nil
}

func (m model) View() string {
	if m.width == 0 {
		return "loading…"
	}

	// Layout: gateway(3) + channels(3) + usage(3) + footer(1)
	// Remaining height splits between sessions and tasks, roughly 50/50.
	w := m.width
	gatewayH := 3
	channelsH := 3
	usageH := 3
	footerH := 1
	remaining := m.height - gatewayH - channelsH - usageH - footerH
	if remaining < 6 {
		remaining = 6
	}
	sessionsH := remaining / 2
	tasksH := remaining - sessionsH
	if sessionsH < 3 {
		sessionsH = 3
	}
	if tasksH < 3 {
		tasksH = 3
	}

	parts := []string{
		renderGatewayLine(m.health, m.hErr, w),
		renderChannelsLine(m.channels, m.chErr, w),
		renderSessionsBox(m.sessions, m.seErr, w, sessionsH),
		renderTasksBox(m.tasks, m.tkErr, w, tasksH),
		renderUsageBox(m.usage, m.uErr, w),
	}

	// Pre-load placeholder text for panels that haven't returned yet.
	// (renderBox handles empty content fine, but a hint is friendlier.)
	if !m.hSeen {
		parts[0] = renderBox("Gateway", dimStyle.Render("…"), w)
	}
	if !m.chSeen {
		parts[1] = renderBox("Channels", dimStyle.Render("…"), w)
	}
	if !m.seSeen {
		parts[2] = renderBox("Sessions", dimStyle.Render("…"), w)
	}
	if !m.tkSeen {
		parts[3] = renderBox("Tasks", dimStyle.Render("…"), w)
	}
	if !m.uSeen {
		parts[4] = renderBox("Usage", dimStyle.Render("…"), w)
	}

	body := strings.Join(parts, "\n")
	footer := lipgloss.NewStyle().Foreground(colMuted).Render(
		"  q quit   r refresh   " + m.lastUpdated(),
	)
	return body + "\n" + footer
}

func (m model) lastUpdated() string {
	if m.lastRefresh.IsZero() {
		return "loading…"
	}
	return "updated " + m.lastRefresh.Format("15:04:05")
}

// ---- main ----

func main() {
	os.Setenv("COLORTERM", "truecolor")
	p := tea.NewProgram(model{}, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "tui error:", err)
		os.Exit(1)
	}
}
