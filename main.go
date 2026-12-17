package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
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
	flag.Parse()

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

	if err := server.Run(ctx, &mcp.StdioTransport{}); err != nil {
		log.Fatalf("mailpit-mcp server failed: %v", err)
	}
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
