package main

import (
	"context"
	"encoding/json"
	"os/exec"
	"time"
)

// runOpenclaw runs `openclaw <args...> --json` with a timeout and returns stdout.
// We don't merge stderr — if openclaw needs to complain, --json should still give
// a parseable error envelope or a non-zero exit code.
func runOpenclaw(timeout time.Duration, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	full := append(args, "--json")
	cmd := exec.CommandContext(ctx, "openclaw", full...)
	return cmd.Output()
}

func fetchHealth() (healthStatus, error) {
	var h healthStatus
	// No --verbose: we want the cached snapshot, not a live probe.
	out, err := runOpenclaw(3*time.Second, "health")
	if err != nil {
		return h, err
	}
	if err := json.Unmarshal(out, &h); err != nil {
		return h, err
	}
	return h, nil
}

func fetchChannels() (channelsStatus, error) {
	var c channelsStatus
	// No --probe per design — we'll do live probes on demand from a keypress later if needed.
	out, err := runOpenclaw(3*time.Second, "channels", "status")
	if err != nil {
		return c, err
	}
	if err := json.Unmarshal(out, &c); err != nil {
		return c, err
	}
	return c, nil
}

func fetchSessions() (sessionsResponse, error) {
	var s sessionsResponse
	// --all-agents so we see every agent store, not just the default.
	out, err := runOpenclaw(3*time.Second, "sessions", "--all-agents")
	if err != nil {
		return s, err
	}
	if err := json.Unmarshal(out, &s); err != nil {
		return s, err
	}
	return s, nil
}

func fetchTasks() (tasksResponse, error) {
	var t tasksResponse
	out, err := runOpenclaw(3*time.Second, "tasks", "list")
	if err != nil {
		return t, err
	}
	if err := json.Unmarshal(out, &t); err != nil {
		return t, err
	}
	return t, nil
}
