# mailpit-mcp

A Go Model Context Protocol (MCP) server for [Mailpit](https://github.com/axllent/mailpit), exposing Mailpit's full REST API v1 and message view endpoints over `stdio`.

## Configuration

Configure via environment variables or CLI flags:

| Flag | Environment Variable | Default | Description |
| --- | --- | --- | --- |
| `--url` | `MAILPIT_URL` | `http://localhost:8025` | Mailpit base URL |
| `--username` | `MAILPIT_USERNAME` | — | UI/API Basic Auth username |
| `--password` | `MAILPIT_PASSWORD` | — | UI/API Basic Auth password |
| `--send-username` | `MAILPIT_SEND_USERNAME` | — | Dedicated Basic Auth username for `/api/v1/send` |
| `--send-password` | `MAILPIT_SEND_PASSWORD` | — | Dedicated Basic Auth password for `/api/v1/send` |
| `--timeout` | `MAILPIT_TIMEOUT` | `30s` | HTTP request timeout |
| `--listen` | `MCP_LISTEN_ADDR` | — | Optional HTTP listen address (e.g. `:8080`) for Streamable HTTP MCP; empty uses `stdio` |
| `--secret-key` | `MCP_SECRET_KEY` | — | Required when `--listen` / `MCP_LISTEN_ADDR` is set; clients must send `Authorization: Bearer <key>` or `X-API-Key: <key>` |

## Build & Run

```bash
go build -o mailpit-mcp .
./mailpit-mcp --url http://localhost:8025
```

### Docker & Compose

```bash
docker compose up -d mailpit
docker compose run --rm -i mailpit-mcp
```

Or build and run the standalone image:

```bash
docker build -t mailpit-mcp:latest .
docker run --rm -i -e MAILPIT_URL=http://host.docker.internal:8025 mailpit-mcp:latest
```

## MCP Client Configuration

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

## Tools (26)

- **System & Config:** `mailpit_get_info`, `mailpit_get_webui_config`
- **Messages & Search:** `mailpit_list_messages`, `mailpit_search_messages`, `mailpit_get_message`, `mailpit_get_message_headers`, `mailpit_get_message_raw`, `mailpit_get_message_html`, `mailpit_get_message_text`, `mailpit_get_attachment`, `mailpit_get_attachment_thumbnail`
- **Actions:** `mailpit_send_message`, `mailpit_set_read_status`, `mailpit_delete_messages`, `mailpit_delete_by_search`, `mailpit_release_message`
- **Quality & Spam Checks:** `mailpit_html_check`, `mailpit_link_check`, `mailpit_spamassassin_check`, `mailpit_rspamd_check`
- **Tags:** `mailpit_list_tags`, `mailpit_set_tags`, `mailpit_rename_tag`, `mailpit_delete_tag`
- **Chaos (SMTP Fault Injection):** `mailpit_get_chaos`, `mailpit_set_chaos`
