package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	keychainService = "Claude Code-credentials"
	usageURL        = "https://api.anthropic.com/api/oauth/usage"
	usageUserAgent  = "claude-code/2.0.31"
	usageBeta       = "oauth-2025-04-20"
)

type claudeCredentials struct {
	ClaudeAIOAuth struct {
		AccessToken string `json:"accessToken"`
	} `json:"claudeAiOauth"`
}

func getClaudeToken() (string, error) {
	var blob []byte
	var err error
	switch runtime.GOOS {
	case "darwin":
		blob, err = readDarwinKeychain()
	case "linux":
		blob, err = readLinuxCredFile()
	default:
		return "", fmt.Errorf("unsupported OS: %s", runtime.GOOS)
	}
	if err != nil {
		return "", err
	}
	var creds claudeCredentials
	if err := json.Unmarshal(blob, &creds); err != nil {
		return "", fmt.Errorf("parse credentials: %w", err)
	}
	if creds.ClaudeAIOAuth.AccessToken == "" {
		return "", errors.New("accessToken empty (try `claude login`)")
	}
	return creds.ClaudeAIOAuth.AccessToken, nil
}

func readDarwinKeychain() ([]byte, error) {
	out, err := exec.Command("security", "find-generic-password", "-s", keychainService, "-w").Output()
	if err != nil {
		return nil, errors.New("no Claude credentials found (try `claude login`)")
	}
	return []byte(strings.TrimSpace(string(out))), nil
}

func readLinuxCredFile() ([]byte, error) {
	dir := os.Getenv("CLAUDE_CONFIG_DIR")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("locate home: %w", err)
		}
		dir = filepath.Join(home, ".claude")
	}
	data, err := os.ReadFile(filepath.Join(dir, ".credentials.json"))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, errors.New("no Claude credentials found (try `claude login`)")
		}
		return nil, fmt.Errorf("read credentials: %w", err)
	}
	return data, nil
}

func fetchUsage() (usageResponse, error) {
	var u usageResponse
	token, err := getClaudeToken()
	if err != nil {
		return u, err
	}
	req, err := http.NewRequest(http.MethodGet, usageURL, nil)
	if err != nil {
		return u, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", usageUserAgent)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("anthropic-beta", usageBeta)

	resp, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
	if err != nil {
		return u, fmt.Errorf("http: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return u, fmt.Errorf("read body: %w", err)
	}
	if resp.StatusCode == http.StatusUnauthorized {
		return u, errors.New("token rejected (try `claude login`)")
	}
	if resp.StatusCode >= 400 {
		return u, fmt.Errorf("api error %d", resp.StatusCode)
	}
	if err := json.Unmarshal(body, &u); err != nil {
		return u, fmt.Errorf("decode: %w", err)
	}
	return u, nil
}
