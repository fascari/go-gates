package ide

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	handshakeTimeout = 10 * time.Second
	inspectTimeout   = 120 * time.Second
	maxBody          = 16 << 20
)

type (
	client struct {
		url     string
		session string
		nextID  int
	}

	request struct {
		JSONRPC string `json:"jsonrpc"`
		ID      *int   `json:"id,omitempty"`
		Method  string `json:"method"`
		Params  any    `json:"params,omitempty"`
	}

	inspection struct {
		Errors []json.RawMessage `json:"errors"`
	}
)

func (c *client) open(ctx context.Context) error {
	c.nextID = 1
	initialize := request{
		ID:     new(c.nextID),
		Method: "initialize",
		Params: map[string]any{
			"protocolVersion": "2025-06-18",
			"capabilities":    map[string]any{},
			"clientInfo": map[string]string{
				"name":    "go-gates",
				"version": "1",
			},
		},
	}
	_, header, err := c.post(ctx, handshakeTimeout, initialize)
	if err != nil {
		return err
	}
	c.session = header.Get("Mcp-Session-Id")
	if c.session == "" {
		return errors.New("IDE server returned no mcp-session-id")
	}
	_, _, err = c.post(ctx, handshakeTimeout, request{
		Method: "notifications/initialized",
	})
	return err
}

func (c *client) problems(ctx context.Context, project, file string) ([]json.RawMessage, error) {
	c.nextID++
	call := request{
		ID:     new(c.nextID),
		Method: "tools/call",
		Params: map[string]any{
			"name": "get_file_problems",
			"arguments": map[string]any{
				"filePath":    file,
				"errorsOnly":  false,
				"timeout":     60000,
				"projectPath": project,
			},
		},
	}
	body, _, err := c.post(ctx, inspectTimeout, call)
	if err != nil {
		return nil, fmt.Errorf("get_file_problems %s: %w", file, err)
	}
	message, err := findMessage(body, c.nextID)
	if err != nil {
		return nil, err
	}
	return inspectionOf(message)
}

func inspectionOf(message rpcMessage) ([]json.RawMessage, error) {
	if message.Error != nil {
		return nil, message.Error
	}
	if message.Result == nil {
		return nil, fmt.Errorf("%w: the reply has neither a result nor an error", errUnreadable)
	}
	var joined strings.Builder
	for _, content := range message.Result.Content {
		_, _ = joined.WriteString(content.Text)
	}
	text := joined.String()
	if message.Result.IsError {
		return nil, errors.New(text)
	}
	var found inspection
	if err := json.Unmarshal([]byte(text), &found); err != nil {
		return nil, fmt.Errorf("the inspection result is not JSON: %.200s", text)
	}
	return found.Errors, nil
}

func (c *client) post(ctx context.Context, timeout time.Duration, message request) ([]byte, http.Header, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	message.JSONRPC = "2.0"
	payload, err := json.Marshal(message)
	if err != nil {
		return nil, nil, fmt.Errorf("encoding %s: %w", message.Method, err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, bytes.NewReader(payload))
	if err != nil {
		return nil, nil, fmt.Errorf("IDE server url %q: %w", c.url, err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if c.session != "" {
		req.Header.Set("Mcp-Session-Id", c.session)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, nil, fmt.Errorf("IDE server not reachable at %s, is its MCP server enabled?: %w", c.url, err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, nil, fmt.Errorf("IDE server answered HTTP %d at %s", resp.StatusCode, c.url)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %w", errUnreadable, err)
	}
	return body, resp.Header, nil
}
