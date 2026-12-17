package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestNewClientValidation(t *testing.T) {
	c, err := NewClient(Config{})
	if err != nil {
		t.Fatalf("expected default URL to succeed, got %v", err)
	}
	if c.baseURL != "http://localhost:8025" {
		t.Fatalf("expected default baseURL http://localhost:8025, got %q", c.baseURL)
	}

	if _, err := NewClient(Config{BaseURL: "ftp://localhost:8025"}); err == nil {
		t.Fatal("expected invalid scheme error")
	}
	if _, err := NewClient(Config{BaseURL: "not-a-url"}); err == nil {
		t.Fatal("expected invalid URL error")
	}
}

func TestAllToolsEndToEnd(t *testing.T) {
	type recordedReq struct {
		method      string
		escapedPath string
		query       string
		user        string
		pass        string
	}
	var last recordedReq

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, p, _ := r.BasicAuth()
		last = recordedReq{
			method:      r.Method,
			escapedPath: r.URL.EscapedPath(),
			query:       r.URL.RawQuery,
			user:        u,
			pass:        p,
		}

		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/info":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"Version":"v1.27.0","Messages":1}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/messages":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"total":1,"messages":[]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/search":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"total":0,"messages":[]}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/send":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"ID":"msg-1"}`))
		case r.Method == http.MethodPut && r.URL.Path == "/api/v1/messages":
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodGet && r.URL.Path == "/view/latest.html":
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(`<p>Hello</p>`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/message/m1/part/p1":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write([]byte{0x89, 0x50, 0x4e, 0x47})
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/message/m1/part/p2":
			w.Header().Set("Content-Type", "application/pdf")
			_, _ = w.Write([]byte("%PDF-1.4"))
		case r.Method == http.MethodPut && r.URL.Path == "/api/v1/tags/old%20tag":
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/message/missing":
			http.Error(w, "message not found", http.StatusNotFound)
		default:
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"ok":true}`))
		}
	}))
	defer srv.Close()

	client, err := NewClient(Config{
		BaseURL:      srv.URL,
		Username:     "ui-user",
		Password:     "ui-pass",
		SendUsername: "send-user",
		SendPassword: "send-pass",
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	server := mcp.NewServer(&mcp.Implementation{Name: "mailpit-mcp", Version: "test"}, nil)
	RegisterTools(server, client)

	t1, t2 := mcp.NewInMemoryTransports()
	ctx := context.Background()
	ss, err := server.Connect(ctx, t1, nil)
	if err != nil {
		t.Fatalf("server.Connect: %v", err)
	}
	defer ss.Close()

	mcpClient := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "test"}, nil)
	cs, err := mcpClient.Connect(ctx, t2, nil)
	if err != nil {
		t.Fatalf("client.Connect: %v", err)
	}
	defer cs.Close()

	toolsRes, err := cs.ListTools(ctx, nil)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	if len(toolsRes.Tools) != 26 {
		t.Fatalf("expected 26 tools, got %d", len(toolsRes.Tools))
	}

	// 1. General API uses UI basic auth
	res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "mailpit_get_info"})
	if err != nil || res.IsError {
		t.Fatalf("mailpit_get_info failed: err=%v res=%+v", err, res)
	}
	if last.user != "ui-user" || last.pass != "ui-pass" {
		t.Fatalf("expected ui basic auth, got %q:%q", last.user, last.pass)
	}

	// 2. Send API uses dedicated Send basic auth
	res, err = cs.CallTool(ctx, &mcp.CallToolParams{
		Name: "mailpit_send_message",
		Arguments: map[string]any{
			"From":    map[string]any{"Email": "sender@example.com"},
			"Subject": "Hi",
		},
	})
	if err != nil || res.IsError {
		t.Fatalf("mailpit_send_message failed: err=%v res=%+v", err, res)
	}
	if last.user != "send-user" || last.pass != "send-pass" {
		t.Fatalf("expected send basic auth, got %q:%q", last.user, last.pass)
	}

	// 3. Query params & path escaping
	_, err = cs.CallTool(ctx, &mcp.CallToolParams{
		Name: "mailpit_search_messages",
		Arguments: map[string]any{
			"query": "from:alice",
			"limit": 10,
			"tz":    "Asia/Jakarta",
		},
	})
	if err != nil || !strings.Contains(last.query, "query=from%3Aalice") || !strings.Contains(last.query, "limit=10") {
		t.Fatalf("unexpected search query: err=%v query=%q", err, last.query)
	}

	res, err = cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "mailpit_rename_tag",
		Arguments: map[string]any{"tag": "old tag", "name": "new tag"},
	})
	if err != nil || res.IsError || last.escapedPath != "/api/v1/tags/old%20tag" {
		t.Fatalf("unexpected rename tag: err=%v path=%q", err, last.escapedPath)
	}

	// 4. Empty 200 body -> "ok"
	res, err = cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "mailpit_set_read_status",
		Arguments: map[string]any{"read": true},
	})
	if err != nil || res.IsError {
		t.Fatalf("mailpit_set_read_status failed: %v", err)
	}
	if tc, ok := res.Content[0].(*mcp.TextContent); !ok || tc.Text != "ok" {
		t.Fatalf("expected 'ok' text content, got %#v", res.Content[0])
	}

	// 5. Image attachment -> ImageContent
	res, err = cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "mailpit_get_attachment",
		Arguments: map[string]any{"id": "m1", "part_id": "p1"},
	})
	if err != nil || res.IsError {
		t.Fatalf("image attachment failed: %v", err)
	}
	if ic, ok := res.Content[0].(*mcp.ImageContent); !ok || ic.MIMEType != "image/png" {
		t.Fatalf("expected ImageContent image/png, got %#v", res.Content[0])
	}

	// 6. Binary attachment -> base64 JSON payload
	res, err = cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "mailpit_get_attachment",
		Arguments: map[string]any{"id": "m1", "part_id": "p2"},
	})
	if err != nil || res.IsError {
		t.Fatalf("pdf attachment failed: %v", err)
	}
	var bin struct {
		ContentType   string `json:"content_type"`
		SizeBytes     int    `json:"size_bytes"`
		ContentBase64 string `json:"content_base64"`
	}
	tc := res.Content[0].(*mcp.TextContent)
	if err := json.Unmarshal([]byte(tc.Text), &bin); err != nil || bin.ContentType != "application/pdf" || bin.SizeBytes != 8 {
		t.Fatalf("unexpected binary payload: %s (err=%v)", tc.Text, err)
	}

	// 7. HTTP 404 propagates as tool error
	res, err = cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "mailpit_get_message",
		Arguments: map[string]any{"id": "missing"},
	})
	if err == nil && (res == nil || !res.IsError) {
		t.Fatal("expected error for 404 message")
	}

	// 8. Input validation error
	res, err = cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "mailpit_search_messages",
		Arguments: map[string]any{"query": "   "},
	})
	if err == nil && (res == nil || !res.IsError) {
		t.Fatal("expected validation error for blank query")
	}
}

func TestSecretKeyMiddleware(t *testing.T) {
	if err := validateTransportSecurity(":8080", ""); err == nil {
		t.Fatal("expected error when listen addr is set without secret key")
	}
	if err := validateTransportSecurity(":8080", "super-secret"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := validateTransportSecurity("", ""); err != nil {
		t.Fatalf("unexpected error for stdio mode: %v", err)
	}

	h := requireSecretKey("my-secret-key", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))

	cases := []struct {
		name   string
		header string
		value  string
		want   int
	}{
		{"missing auth", "", "", http.StatusUnauthorized},
		{"wrong bearer", "Authorization", "Bearer wrong", http.StatusUnauthorized},
		{"wrong api key", "X-API-Key", "wrong", http.StatusUnauthorized},
		{"valid bearer", "Authorization", "Bearer my-secret-key", http.StatusOK},
		{"valid bearer lowercase", "Authorization", "bearer my-secret-key", http.StatusOK},
		{"valid api key", "X-API-Key", "my-secret-key", http.StatusOK},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", nil)
			if tc.header != "" {
				req.Header.Set(tc.header, tc.value)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d", rec.Code, tc.want)
			}
		})
	}
}
