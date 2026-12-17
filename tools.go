package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"mime"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// RegisterTools registers all 26 Mailpit API v1 & view tools on s.
func RegisterTools(s *mcp.Server, c *Client) {
	// System & Config
	registerNoArgGet(s, c, "mailpit_get_info", "Get Mailpit server version, database path, runtime stats, and message counts.", "/api/v1/info")
	registerNoArgGet(s, c, "mailpit_get_webui_config", "Get Mailpit web UI configuration (label, spam checks, chaos, release enabled, etc.).", "/api/v1/webui")

	// Messages & Search
	mcp.AddTool(s, &mcp.Tool{
		Name:        "mailpit_list_messages",
		Description: "List messages in Mailpit ordered from newest to oldest.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args listMessagesArgs) (*mcp.CallToolResult, any, error) {
		b, _, err := c.do(ctx, http.MethodGet, "/api/v1/messages", paginationQuery(args.Start, args.Limit), nil, false)
		return wrapText(b, err)
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "mailpit_search_messages",
		Description: "Search messages using Mailpit query syntax (e.g. 'from:alice subject:reset is:unread tag:auth before:2026-01-01').",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args searchMessagesArgs) (*mcp.CallToolResult, any, error) {
		if strings.TrimSpace(args.Query) == "" {
			return nil, nil, fmt.Errorf("query is required")
		}
		q := paginationQuery(args.Start, args.Limit)
		q.Set("query", args.Query)
		if args.TZ != "" {
			q.Set("tz", args.TZ)
		}
		b, _, err := c.do(ctx, http.MethodGet, "/api/v1/search", q, nil, false)
		return wrapText(b, err)
	})

	registerMsgGet(s, c, "mailpit_get_message", "Get full message summary (headers, text/html bodies, attachments, tags). Use id='latest' for the newest message.", "")
	registerMsgGet(s, c, "mailpit_get_message_headers", "Get all raw email headers for a message. Supports id='latest'.", "/headers")
	registerMsgGet(s, c, "mailpit_get_message_raw", "Get the raw EML source of a message. Supports id='latest'.", "/raw")
	registerMsgGet(s, c, "mailpit_get_message_text", "Get the rendered plain-text body of a message. Supports id='latest'.", "")

	mcp.AddTool(s, &mcp.Tool{
		Name:        "mailpit_get_message_html",
		Description: "Get the rendered HTML body of a message. Supports id='latest'.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args messageHTMLArgs) (*mcp.CallToolResult, any, error) {
		id, err := escapeRequired(args.ID, "id")
		if err != nil {
			return nil, nil, err
		}
		q := url.Values{}
		if args.Embed {
			q.Set("embed", "1")
		}
		b, _, err := c.do(ctx, http.MethodGet, "/view/"+id+".html", q, nil, false)
		return wrapText(b, err)
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "mailpit_get_attachment",
		Description: "Download a message attachment or MIME part by message ID and part ID. Returns images inline or text/base64.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args attachmentArgs) (*mcp.CallToolResult, any, error) {
		id, err := escapeRequired(args.ID, "id")
		if err != nil {
			return nil, nil, err
		}
		partID, err := escapeRequired(args.PartID, "part_id")
		if err != nil {
			return nil, nil, err
		}
		b, ct, err := c.do(ctx, http.MethodGet, "/api/v1/message/"+id+"/part/"+partID, nil, nil, false)
		if err != nil {
			return nil, nil, err
		}
		return binaryResult(b, ct), nil, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "mailpit_get_attachment_thumbnail",
		Description: "Get an image thumbnail for an image attachment by message ID and part ID.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args attachmentArgs) (*mcp.CallToolResult, any, error) {
		id, err := escapeRequired(args.ID, "id")
		if err != nil {
			return nil, nil, err
		}
		partID, err := escapeRequired(args.PartID, "part_id")
		if err != nil {
			return nil, nil, err
		}
		b, ct, err := c.do(ctx, http.MethodGet, "/api/v1/message/"+id+"/part/"+partID+"/thumb", nil, nil, false)
		if err != nil {
			return nil, nil, err
		}
		return binaryResult(b, ct), nil, nil
	})

	// Message Actions
	mcp.AddTool(s, &mcp.Tool{
		Name:        "mailpit_send_message",
		Description: "Send an email message into Mailpit via its HTTP Send API (supports From, To, Cc, Bcc, ReplyTo, Subject, Text, HTML, Headers, Tags, and base64 Attachments).",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args sendMessageArgs) (*mcp.CallToolResult, any, error) {
		if strings.TrimSpace(args.From.Email) == "" {
			return nil, nil, fmt.Errorf("from.email is required")
		}
		b, _, err := c.do(ctx, http.MethodPost, "/api/v1/send", nil, args, true)
		return wrapText(b, err)
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "mailpit_set_read_status",
		Description: "Mark messages as read or unread by IDs, by search query, or all messages if both ids and search are omitted.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args setReadStatusArgs) (*mcp.CallToolResult, any, error) {
		q := url.Values{}
		if args.TZ != "" {
			q.Set("tz", args.TZ)
		}
		body := struct {
			IDs    []string `json:"IDs,omitempty"`
			Read   bool     `json:"Read"`
			Search string   `json:"Search,omitempty"`
		}{IDs: args.IDs, Read: args.Read, Search: args.Search}
		b, _, err := c.do(ctx, http.MethodPut, "/api/v1/messages", q, body, false)
		return wrapOK(b, err)
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "mailpit_delete_messages",
		Description: "Delete specific messages by IDs, or delete ALL messages if ids is empty/omitted.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args deleteMessagesArgs) (*mcp.CallToolResult, any, error) {
		body := struct {
			IDs []string `json:"IDs,omitempty"`
		}{IDs: args.IDs}
		b, _, err := c.do(ctx, http.MethodDelete, "/api/v1/messages", nil, body, false)
		return wrapOK(b, err)
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "mailpit_delete_by_search",
		Description: "Delete all messages matching a Mailpit search query.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args deleteBySearchArgs) (*mcp.CallToolResult, any, error) {
		if strings.TrimSpace(args.Query) == "" {
			return nil, nil, fmt.Errorf("query is required")
		}
		q := url.Values{}
		q.Set("query", args.Query)
		if args.TZ != "" {
			q.Set("tz", args.TZ)
		}
		b, _, err := c.do(ctx, http.MethodDelete, "/api/v1/search", q, nil, false)
		return wrapOK(b, err)
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "mailpit_release_message",
		Description: "Release (relay/forward) a stored message to one or more email addresses via Mailpit's configured SMTP relay.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args releaseMessageArgs) (*mcp.CallToolResult, any, error) {
		id, err := escapeRequired(args.ID, "id")
		if err != nil {
			return nil, nil, err
		}
		if len(args.To) == 0 {
			return nil, nil, fmt.Errorf("to must contain at least one email address")
		}
		body := struct {
			To []string `json:"To"`
		}{To: args.To}
		b, _, err := c.do(ctx, http.MethodPost, "/api/v1/message/"+id+"/release", nil, body, false)
		return wrapOK(b, err)
	})

	// Quality & Deliverability Checks
	registerMsgGet(s, c, "mailpit_html_check", "Run HTML email client compatibility check on a message. Supports id='latest'.", "/html-check")

	mcp.AddTool(s, &mcp.Tool{
		Name:        "mailpit_link_check",
		Description: "Check all links in a message for HTTP status/reachability. Supports id='latest'.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args linkCheckArgs) (*mcp.CallToolResult, any, error) {
		id, err := escapeRequired(args.ID, "id")
		if err != nil {
			return nil, nil, err
		}
		q := url.Values{}
		if args.Follow {
			q.Set("follow", "true")
		}
		b, _, err := c.do(ctx, http.MethodGet, "/api/v1/message/"+id+"/link-check", q, nil, false)
		return wrapText(b, err)
	})

	registerMsgGet(s, c, "mailpit_spamassassin_check", "Run SpamAssassin check on a message (requires SpamAssassin enabled on Mailpit). Supports id='latest'.", "/sa-check")
	registerMsgGet(s, c, "mailpit_rspamd_check", "Run Rspamd check on a message (requires Rspamd enabled on Mailpit). Supports id='latest'.", "/rspamd-check")

	// Tags
	registerNoArgGet(s, c, "mailpit_list_tags", "List all current message tags in Mailpit.", "/api/v1/tags")

	mcp.AddTool(s, &mcp.Tool{
		Name:        "mailpit_set_tags",
		Description: "Set tags on one or more messages (replaces existing tags on those messages).",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args setTagsArgs) (*mcp.CallToolResult, any, error) {
		if len(args.IDs) == 0 {
			return nil, nil, fmt.Errorf("ids must contain at least one message id")
		}
		tags := args.Tags
		if tags == nil {
			tags = []string{}
		}
		body := struct {
			IDs  []string `json:"IDs"`
			Tags []string `json:"Tags"`
		}{IDs: args.IDs, Tags: tags}
		b, _, err := c.do(ctx, http.MethodPut, "/api/v1/tags", nil, body, false)
		return wrapOK(b, err)
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "mailpit_rename_tag",
		Description: "Rename an existing tag across all messages.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args renameTagArgs) (*mcp.CallToolResult, any, error) {
		tag, err := escapeRequired(args.Tag, "tag")
		if err != nil {
			return nil, nil, err
		}
		if strings.TrimSpace(args.Name) == "" {
			return nil, nil, fmt.Errorf("name is required")
		}
		body := struct {
			Name string `json:"Name"`
		}{Name: args.Name}
		b, _, err := c.do(ctx, http.MethodPut, "/api/v1/tags/"+tag, nil, body, false)
		return wrapOK(b, err)
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "mailpit_delete_tag",
		Description: "Delete a tag from Mailpit.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args deleteTagArgs) (*mcp.CallToolResult, any, error) {
		tag, err := escapeRequired(args.Tag, "tag")
		if err != nil {
			return nil, nil, err
		}
		b, _, err := c.do(ctx, http.MethodDelete, "/api/v1/tags/"+tag, nil, nil, false)
		return wrapOK(b, err)
	})

	// Chaos Engineering
	registerNoArgGet(s, c, "mailpit_get_chaos", "Get current SMTP Chaos fault-injection triggers (requires --enable-chaos on Mailpit).", "/api/v1/chaos")

	mcp.AddTool(s, &mcp.Tool{
		Name:        "mailpit_set_chaos",
		Description: "Configure SMTP Chaos fault-injection triggers (Sender, Recipient, Authentication) with SMTP ErrorCode (400-599) and Probability (0-100).",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args chaosTriggersArgs) (*mcp.CallToolResult, any, error) {
		b, _, err := c.do(ctx, http.MethodPut, "/api/v1/chaos", nil, args, false)
		return wrapText(b, err)
	})
}

func registerNoArgGet(s *mcp.Server, c *Client, name, desc, path string) {
	mcp.AddTool(s, &mcp.Tool{Name: name, Description: desc}, func(ctx context.Context, _ *mcp.CallToolRequest, _ emptyArgs) (*mcp.CallToolResult, any, error) {
		b, _, err := c.do(ctx, http.MethodGet, path, nil, nil, false)
		return wrapText(b, err)
	})
}

func registerMsgGet(s *mcp.Server, c *Client, name, desc, suffix string) {
	mcp.AddTool(s, &mcp.Tool{Name: name, Description: desc}, func(ctx context.Context, _ *mcp.CallToolRequest, args messageIDArgs) (*mcp.CallToolResult, any, error) {
		id, err := escapeRequired(args.ID, "id")
		if err != nil {
			return nil, nil, err
		}
		path := "/api/v1/message/" + id + suffix
		if name == "mailpit_get_message_text" {
			path = "/view/" + id + ".txt"
		}
		b, _, err := c.do(ctx, http.MethodGet, path, nil, nil, false)
		return wrapText(b, err)
	})
}

func escapeRequired(val, field string) (string, error) {
	trimmed := strings.TrimSpace(val)
	if trimmed == "" {
		return "", fmt.Errorf("%s is required", field)
	}
	return url.PathEscape(trimmed), nil
}

func paginationQuery(start, limit int) url.Values {
	q := url.Values{}
	if start > 0 {
		q.Set("start", strconv.Itoa(start))
	}
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	return q
}

func wrapText(b []byte, err error) (*mcp.CallToolResult, any, error) {
	if err != nil {
		return nil, nil, err
	}
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(b)}}}, nil, nil
}

func wrapOK(b []byte, err error) (*mcp.CallToolResult, any, error) {
	if err != nil {
		return nil, nil, err
	}
	text := strings.TrimSpace(string(b))
	if text == "" {
		text = "ok"
	}
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: text}}}, nil, nil
}

func binaryResult(b []byte, contentType string) *mcp.CallToolResult {
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil || mediaType == "" {
		mediaType = http.DetectContentType(b)
	}
	if strings.HasPrefix(mediaType, "image/") {
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.ImageContent{Data: b, MIMEType: mediaType}},
		}
	}
	if strings.HasPrefix(mediaType, "text/") || mediaType == "application/json" || mediaType == "application/xml" {
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: string(b)}},
		}
	}
	payload, _ := json.Marshal(struct {
		ContentType   string `json:"content_type"`
		SizeBytes     int    `json:"size_bytes"`
		ContentBase64 string `json:"content_base64"`
	}{
		ContentType:   mediaType,
		SizeBytes:     len(b),
		ContentBase64: base64.StdEncoding.EncodeToString(b),
	})
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: string(payload)}},
	}
}

// ---- Tool Input Schemas ----

type emptyArgs struct{}

type messageIDArgs struct {
	ID string `json:"id" jsonschema:"Message database ID or 'latest'"`
}

type messageHTMLArgs struct {
	ID    string `json:"id" jsonschema:"Message database ID or 'latest'"`
	Embed bool   `json:"embed,omitempty" jsonschema:"Inline-embed images in the rendered HTML"`
}

type attachmentArgs struct {
	ID     string `json:"id" jsonschema:"Message database ID or 'latest'"`
	PartID string `json:"part_id" jsonschema:"Attachment or MIME part ID"`
}

type listMessagesArgs struct {
	Start int `json:"start,omitempty" jsonschema:"Pagination offset (default 0)"`
	Limit int `json:"limit,omitempty" jsonschema:"Maximum number of messages to return (default 50)"`
}

type searchMessagesArgs struct {
	Query string `json:"query" jsonschema:"Mailpit search query"`
	Start int    `json:"start,omitempty" jsonschema:"Pagination offset (default 0)"`
	Limit int    `json:"limit,omitempty" jsonschema:"Maximum number of messages to return (default 50)"`
	TZ    string `json:"tz,omitempty" jsonschema:"Optional IANA timezone for before:/after: filters (e.g. 'Asia/Jakarta')"`
}

type sendAddress struct {
	Email string `json:"Email" jsonschema:"Email address"`
	Name  string `json:"Name,omitempty" jsonschema:"Optional display name"`
}

type sendAttachment struct {
	Filename    string `json:"Filename" jsonschema:"Attachment filename"`
	Content     string `json:"Content" jsonschema:"Base64-encoded file content"`
	ContentType string `json:"ContentType,omitempty" jsonschema:"Optional MIME type (auto-detected if omitted)"`
	ContentID   string `json:"ContentID,omitempty" jsonschema:"Optional Content-ID (cid) for inline attachment"`
}

type sendMessageArgs struct {
	From        sendAddress       `json:"From" jsonschema:"Sender address"`
	To          []sendAddress     `json:"To,omitempty" jsonschema:"Primary recipients"`
	Cc          []sendAddress     `json:"Cc,omitempty" jsonschema:"CC recipients"`
	Bcc         []string          `json:"Bcc,omitempty" jsonschema:"BCC recipient email addresses"`
	ReplyTo     []sendAddress     `json:"ReplyTo,omitempty" jsonschema:"Reply-To addresses"`
	Subject     string            `json:"Subject,omitempty" jsonschema:"Email subject"`
	Text        string            `json:"Text,omitempty" jsonschema:"Plain-text body"`
	HTML        string            `json:"HTML,omitempty" jsonschema:"HTML body"`
	Headers     map[string]string `json:"Headers,omitempty" jsonschema:"Optional custom headers as key/value pairs"`
	Tags        []string          `json:"Tags,omitempty" jsonschema:"Mailpit tags to apply"`
	Attachments []sendAttachment  `json:"Attachments,omitempty" jsonschema:"Base64-encoded attachments"`
}

type setReadStatusArgs struct {
	IDs    []string `json:"ids,omitempty" jsonschema:"Optional message IDs to update"`
	Read   bool     `json:"read" jsonschema:"true to mark as read, false to mark as unread"`
	Search string   `json:"search,omitempty" jsonschema:"Optional search query to match messages"`
	TZ     string   `json:"tz,omitempty" jsonschema:"Optional IANA timezone for before:/after: search filters"`
}

type deleteMessagesArgs struct {
	IDs []string `json:"ids,omitempty" jsonschema:"Message IDs to delete; omit or pass empty array to delete all messages"`
}

type deleteBySearchArgs struct {
	Query string `json:"query" jsonschema:"Mailpit search query matching messages to delete"`
	TZ    string `json:"tz,omitempty" jsonschema:"Optional IANA timezone for before:/after: filters"`
}

type releaseMessageArgs struct {
	ID string   `json:"id" jsonschema:"Message database ID"`
	To []string `json:"to" jsonschema:"Recipient email addresses to relay the message to"`
}

type linkCheckArgs struct {
	ID     string `json:"id" jsonschema:"Message database ID or 'latest'"`
	Follow bool   `json:"follow,omitempty" jsonschema:"Follow HTTP redirects when checking links"`
}

type setTagsArgs struct {
	IDs  []string `json:"ids" jsonschema:"Message database IDs"`
	Tags []string `json:"tags" jsonschema:"Tag names to set on the messages"`
}

type renameTagArgs struct {
	Tag  string `json:"tag" jsonschema:"Existing tag name"`
	Name string `json:"name" jsonschema:"New tag name"`
}

type deleteTagArgs struct {
	Tag string `json:"tag" jsonschema:"Tag name to delete"`
}

type chaosTrigger struct {
	ErrorCode   int `json:"ErrorCode" jsonschema:"SMTP error code to return (400-599)"`
	Probability int `json:"Probability" jsonschema:"Probability percentage (0-100)"`
}

type chaosTriggersArgs struct {
	Authentication *chaosTrigger `json:"Authentication,omitempty" jsonschema:"Trigger for SMTP authentication failures"`
	Recipient      *chaosTrigger `json:"Recipient,omitempty" jsonschema:"Trigger for recipient (To/Cc/Bcc) failures"`
	Sender         *chaosTrigger `json:"Sender,omitempty" jsonschema:"Trigger for sender (From/Sender) failures"`
}
