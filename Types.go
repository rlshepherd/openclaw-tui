package main

// Shapes of the JSON returned by `openclaw <cmd> --json`.
// Fields are intentionally minimal — we only decode what the TUI renders,
// so adding new openclaw fields won't break parsing.

// ---- health ----
// `openclaw health --json` returns a snapshot of the running gateway: top-level
// `ok`, event-loop pressure, loaded plugins, configured channels, and agent
// session summaries. We render its top section in the Gateway panel.

type healthStatus struct {
	OK             bool   `json:"ok"`
	DefaultAgentID string `json:"defaultAgentId"`
	EventLoop      struct {
		Degraded bool     `json:"degraded"`
		Reasons  []string `json:"reasons"`
	} `json:"eventLoop"`
	Plugins struct {
		Loaded []string `json:"loaded"`
		Errors []any    `json:"errors"`
	} `json:"plugins"`
	ChannelOrder []string `json:"channelOrder"`
}

// ---- channels status ----
// `openclaw channels status --json` returns per-channel config + runtime state,
// keyed by channel id, with a separate `channelOrder` list and a parallel
// `channelAccounts` map for per-account detail.

type channelsStatus struct {
	ChannelOrder    []string                    `json:"channelOrder"`
	Channels        map[string]channelEntry     `json:"channels"`
	ChannelAccounts map[string][]channelAccount `json:"channelAccounts,omitempty"`
}

type channelEntry struct {
	Configured bool `json:"configured"`
	Running    bool `json:"running"`
	LastError  any  `json:"lastError"`
}

type channelAccount struct {
	AccountID  string `json:"accountId"`
	Configured bool   `json:"configured"`
	Running    bool   `json:"running"`
	LastError  any    `json:"lastError"`
}

// ---- sessions ----

type sessionsResponse struct {
	Count    int       `json:"count"`
	Sessions []session `json:"sessions"`
}

type session struct {
	Key           string `json:"key"`
	AgentID       string `json:"agentId"`
	Model         string `json:"model"`
	TotalTokens   int    `json:"totalTokens"`
	ContextTokens int    `json:"contextTokens"`
	UpdatedAt     int64  `json:"updatedAt"`
	AgeMs         int64  `json:"ageMs"`
}

// ---- tasks ----

type tasksResponse struct {
	Tasks []task `json:"tasks"`
}

type task struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Runtime   string `json:"runtime"` // subagent | acp | cron | cli
	Status    string `json:"status"`  // queued | running | succeeded | failed | timed_out | cancelled | lost
	StartedAt int64  `json:"startedAt"`
	UpdatedAt int64  `json:"updatedAt"`
}

// ---- claude usage ----
// GET https://api.anthropic.com/api/oauth/usage — we only render extra_usage.

type usageResponse struct {
	ExtraUsage *extraUsage `json:"extra_usage"`
}

type extraUsage struct {
	IsEnabled      bool    `json:"is_enabled"`
	MonthlyLimit   float64 `json:"monthly_limit"` // minor units (cents)
	UsedCredits    float64 `json:"used_credits"`  // minor units (cents)
	Utilization    float64 `json:"utilization"`   // 0–100
	Currency       string  `json:"currency"`
	DisabledReason *string `json:"disabled_reason"`
}
