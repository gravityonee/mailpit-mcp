# mailpit-mcp

A lightweight Go [Model Context Protocol (MCP)](https://modelcontextprotocol.io) server for [Mailpit](https://github.com/axllent/mailpit). Give AI coding assistants (Claude Desktop, Cursor, Windsurf, VS Code, Antigravity) full control over your local SMTP testing inbox: search and read emails, inspect MIME attachments and thumbnails, send messages over HTTP, run HTML/link/spam checks, manage tags, and trigger SMTP Chaos fault injection.

## Why mailpit-mcp

- **Complete Mailpit API v1 coverage (26 tools):** Every REST and message-view endpoint from Mailpit's OpenAPI spec, exposed as typed MCP tools.
- **Dual transport (`stdio` + Streamable HTTP):** Run locally as a `stdio` subprocess or expose over HTTP with `--listen` / `MCP_LISTEN_ADDR`.
- **Built-in security:** Fail-closed secret-key authentication (`MCP_SECRET_KEY` via `Authorization: Bearer` or `X-API-Key` with constant-time comparison) for HTTP mode, plus full support for Mailpit's UI/API Basic Auth and dedicated Send API credentials.
- **Tiny footprint:** Single static Go binary (`CGO_ENABLED=0`) and a **3.8 MB** `scratch` Docker image running as non-root (`65532:65532`).

## Quick Start

### Option 1: Docker & Docker Compose (Recommended)

Run `mailpit-mcp` via Compose against your existing Mailpit instance (`stdio` mode):

```bash
MAILPIT_URL=http://host.docker.internal:8025 docker compose run --rm -i mailpit-mcp
```

Or run `mailpit-mcp` over Streamable HTTP with secret-key protection:

```bash
MAILPIT_URL=http://host.docker.internal:8025 MCP_LISTEN_ADDR=:8080 MCP_SECRET_KEY=replace-with-strong-secret docker compose up -d
```

Build and run the standalone container image:

```bash
docker build -t mailpit-mcp:latest .
docker run --rm -i -e MAILPIT_URL=http://host.docker.internal:8025 mailpit-mcp:latest
```

### Option 2: Build from Source (Go)

Requires Go 1.25+:

```bash
git clone https://github.com/gravityonee/mailpit-mcp.git
cd mailpit-mcp
go build -o mailpit-mcp .
./mailpit-mcp --url http://localhost:8025
```

## MCP Client Configuration

### Local (`stdio`)

Add to your MCP client config (Claude Desktop, Cursor, Windsurf, or Antigravity):

```json
{
  "mcpServers": {
    "mailpit": {
      "command": "/path/to/mailpit-mcp",
      "env": {
        "MAILPIT_URL": "http://localhost:8025"
      }
    }
  }
}
```

### Remote / Containerized (Streamable HTTP + Secret Key)

Start the server with `MCP_LISTEN_ADDR=:8080` and `MCP_SECRET_KEY=your-secret-key`, then configure your MCP client to connect to `http://localhost:8080` with `Authorization: Bearer your-secret-key` (or `X-API-Key: your-secret-key`).

## Configuration Reference

All options can be passed as environment variables or CLI flags:

| Flag | Environment Variable | Default | Description |
| --- | --- | --- | --- |
| `--url` | `MAILPIT_URL` | `http://localhost:8025` | Mailpit base URL |
| `--username` | `MAILPIT_USERNAME` | none | Mailpit UI/API Basic Auth username |
| `--password` | `MAILPIT_PASSWORD` | none | Mailpit UI/API Basic Auth password |
| `--send-username` | `MAILPIT_SEND_USERNAME` | none | Dedicated Basic Auth username for `/api/v1/send` (Mailpit v1.26.0+) |
| `--send-password` | `MAILPIT_SEND_PASSWORD` | none | Dedicated Basic Auth password for `/api/v1/send` |
| `--timeout` | `MAILPIT_TIMEOUT` | `30s` | HTTP request timeout |
| `--listen` | `MCP_LISTEN_ADDR` | none | Optional HTTP listen address (e.g. `:8080`) for Streamable HTTP; empty uses `stdio` |
| `--secret-key` | `MCP_SECRET_KEY` | none | Required when `--listen` / `MCP_LISTEN_ADDR` is set; protects HTTP access |

## Available MCP Tools (26)

### Messages & Search
- `mailpit_list_messages`: List captured messages with pagination (`start`, `limit`).
- `mailpit_search_messages`: Search using Mailpit query syntax (`from:`, `to:`, `subject:`, `is:unread`, `tag:`, `before:`, `after:`, `tz`).
- `mailpit_get_message`: Get full message summary (supports `id: "latest"`).
- `mailpit_get_message_headers`: Get raw email headers for a message.
- `mailpit_get_message_raw`: Get raw `.eml` source for a message.
- `mailpit_get_message_html`: Get rendered HTML body (with optional `embed` for inline images).
- `mailpit_get_message_text`: Get rendered plain-text body.
- `mailpit_get_attachment`: Download a MIME part or attachment (returns `ImageContent` for images, text/base64 otherwise).
- `mailpit_get_attachment_thumbnail`: Get an image thumbnail for an attachment.

### Message Actions & Sending
- `mailpit_send_message`: Send an email via Mailpit's HTTP Send API (`From`, `To`, `Cc`, `Bcc`, `ReplyTo`, `Subject`, `Text`, `HTML`, `Headers`, `Tags`, base64 `Attachments`).
- `mailpit_set_read_status`: Mark messages read or unread by IDs, search query, or all.
- `mailpit_delete_messages`: Delete specific messages by IDs, or delete all messages when `ids` is omitted.
- `mailpit_delete_by_search`: Delete all messages matching a search query.
- `mailpit_release_message`: Release (relay/forward) a stored message through Mailpit's configured SMTP relay.

### Email Quality & Spam Checks
- `mailpit_html_check`: Run HTML email client compatibility analysis.
- `mailpit_link_check`: Check all links in a message for HTTP reachability (`follow` redirects option).
- `mailpit_spamassassin_check`: Run SpamAssassin scoring on a message (when enabled on Mailpit).
- `mailpit_rspamd_check`: Run Rspamd scoring on a message (when enabled on Mailpit).

### Tags
- `mailpit_list_tags`: List all existing tags.
- `mailpit_set_tags`: Set tags on one or more messages.
- `mailpit_rename_tag`: Rename an existing tag.
- `mailpit_delete_tag`: Delete a tag across messages.

### Chaos Engineering (SMTP Fault Injection)
- `mailpit_get_chaos`: Read current SMTP Chaos triggers (requires `--enable-chaos` on Mailpit).
- `mailpit_set_chaos`: Configure `Sender`, `Recipient`, and `Authentication` failure triggers (`ErrorCode` 400-599, `Probability` 0-100).

### Server & Diagnostics
- `mailpit_get_info`: Get Mailpit version, database path, runtime stats, and message counts.
- `mailpit_get_webui_config`: Get Mailpit web UI configuration and enabled features.

## Development

```bash
go vet ./...
go test -v ./...
```
