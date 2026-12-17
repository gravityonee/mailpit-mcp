package main

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	urlFlag := flag.String("url", envOr("MAILPIT_URL", "http://localhost:8025"), "Mailpit base URL")
	userFlag := flag.String("username", os.Getenv("MAILPIT_USERNAME"), "Mailpit UI/API basic auth username")
	passFlag := flag.String("password", os.Getenv("MAILPIT_PASSWORD"), "Mailpit UI/API basic auth password")
	sendUserFlag := flag.String("send-username", os.Getenv("MAILPIT_SEND_USERNAME"), "Dedicated Mailpit Send API basic auth username")
	sendPassFlag := flag.String("send-password", os.Getenv("MAILPIT_SEND_PASSWORD"), "Dedicated Mailpit Send API basic auth password")
	timeoutFlag := flag.Duration("timeout", envDuration("MAILPIT_TIMEOUT", 30*time.Second), "HTTP request timeout")
	listenFlag := flag.String("listen", os.Getenv("MCP_LISTEN_ADDR"), "Optional HTTP listen address (e.g. :8080) for Streamable HTTP MCP; empty uses stdio")
	secretFlag := flag.String("secret-key", os.Getenv("MCP_SECRET_KEY"), "Secret key required for HTTP MCP access (Authorization: Bearer <key> or X-API-Key)")
	flag.Parse()

	if err := validateTransportSecurity(*listenFlag, *secretFlag); err != nil {
		log.Fatalf("mailpit-mcp security error: %v", err)
	}

	client, err := NewClient(Config{
		BaseURL:      *urlFlag,
		Username:     *userFlag,
		Password:     *passFlag,
		SendUsername: *sendUserFlag,
		SendPassword: *sendPassFlag,
		Timeout:      *timeoutFlag,
	})
	if err != nil {
		log.Fatalf("mailpit-mcp config error: %v", err)
	}

	server := mcp.NewServer(&mcp.Implementation{
		Name:    "mailpit-mcp",
		Version: "0.1.0",
	}, nil)
	RegisterTools(server, client)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	if addr := strings.TrimSpace(*listenFlag); addr != "" {
		handler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
			return server
		}, nil)
		srv := &http.Server{
			Addr:              addr,
			Handler:           requireSecretKey(*secretFlag, handler),
			ReadHeaderTimeout: 10 * time.Second,
		}
		go func() {
			<-ctx.Done()
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = srv.Shutdown(shutdownCtx)
		}()
		log.Printf("mailpit-mcp listening on %s (Streamable HTTP, secret-key auth enabled)", addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("mailpit-mcp HTTP server failed: %v", err)
		}
		return
	}

	if err := server.Run(ctx, &mcp.StdioTransport{}); err != nil {
		log.Fatalf("mailpit-mcp server failed: %v", err)
	}
}

func validateTransportSecurity(listenAddr, secretKey string) error {
	if strings.TrimSpace(listenAddr) != "" && strings.TrimSpace(secretKey) == "" {
		return fmt.Errorf("MCP_SECRET_KEY (or --secret-key) is required when MCP_LISTEN_ADDR is set")
	}
	return nil
}

func requireSecretKey(secret string, next http.Handler) http.Handler {
	expected := sha256.Sum256([]byte(secret))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := extractToken(r)
		if token == "" {
			writeUnauthorized(w)
			return
		}
		actual := sha256.Sum256([]byte(token))
		if subtle.ConstantTimeCompare(actual[:], expected[:]) != 1 {
			writeUnauthorized(w)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func extractToken(r *http.Request) string {
	if auth := strings.TrimSpace(r.Header.Get("Authorization")); len(auth) > 7 && strings.EqualFold(auth[:7], "Bearer ") {
		return strings.TrimSpace(auth[7:])
	}
	return strings.TrimSpace(r.Header.Get("X-API-Key"))
}

func writeUnauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", "Bearer")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	_, _ = w.Write([]byte(`{"error":"unauthorized"}`))
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envDuration(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}
