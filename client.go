package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// shortcut: 32 MiB response body cap, raise or stream if handling larger attachments.
const maxResponseBytes = 32 << 20

// Config holds connection and authentication settings for a Mailpit server.
type Config struct {
	BaseURL      string
	Username     string
	Password     string
	SendUsername string
	SendPassword string
	Timeout      time.Duration
}

// Client is a minimal HTTP client for Mailpit's REST API v1 and view endpoints.
type Client struct {
	baseURL      string
	username     string
	password     string
	sendUsername string
	sendPassword string
	http         *http.Client
}

// NewClient creates a Mailpit API client from cfg.
func NewClient(cfg Config) (*Client, error) {
	base := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if base == "" {
		base = "http://localhost:8025"
	}
	u, err := url.Parse(base)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, fmt.Errorf("invalid Mailpit base URL %q: must be http(s)://host[:port]", base)
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	return &Client{
		baseURL:      base,
		username:     cfg.Username,
		password:     cfg.Password,
		sendUsername: cfg.SendUsername,
		sendPassword: cfg.SendPassword,
		http:         &http.Client{Timeout: timeout},
	}, nil
}

func (c *Client) do(ctx context.Context, method, path string, query url.Values, body any, sendAPI bool) ([]byte, string, error) {
	target := c.baseURL + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}

	var reqBody io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, "", fmt.Errorf("marshal request body: %w", err)
		}
		reqBody = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, target, reqBody)
	if err != nil {
		return nil, "", fmt.Errorf("build request: %w", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	user, pass := c.username, c.password
	if sendAPI && (c.sendUsername != "" || c.sendPassword != "") {
		user, pass = c.sendUsername, c.sendPassword
	}
	if user != "" || pass != "" {
		req.SetBasicAuth(user, pass)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("mailpit request %s %s: %w", method, path, err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return nil, "", fmt.Errorf("read response %s %s: %w", method, path, err)
	}

	ct := resp.Header.Get("Content-Type")
	if resp.StatusCode >= 400 {
		msg := strings.TrimSpace(string(data))
		if msg == "" {
			msg = http.StatusText(resp.StatusCode)
		}
		return nil, ct, fmt.Errorf("mailpit %s %s failed (%d): %s", method, path, resp.StatusCode, msg)
	}

	return data, ct, nil
}
