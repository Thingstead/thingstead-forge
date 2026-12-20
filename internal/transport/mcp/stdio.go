package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"sync"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// The SDK's default stdio reader ends the session on a malformed envelope.
// Isolate each line first so a rejected request cannot poison the next one.
// The SDK still decodes messages and handles negotiation, dispatch and cancellation.
type stdio struct {
	in  io.ReadCloser
	out io.Writer
}

func (s stdio) Connect(context.Context) (sdk.Connection, error) {
	lines := bufio.NewScanner(s.in)
	lines.Buffer(nil, sdk.DefaultMaxLineLength)
	return &connection{stdio: s, lines: lines}, nil
}

type connection struct {
	stdio
	lines     *bufio.Scanner
	writes    sync.Mutex
	closeOnce sync.Once
}

func (c *connection) SessionID() string { return "" }
func (c *connection) Close() error {
	var err error
	c.closeOnce.Do(func() { err = c.in.Close() })
	return err
}

func (c *connection) Read(ctx context.Context) (jsonrpc.Message, error) {
	for c.lines.Scan() {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		req, code := decode(c.lines.Bytes())
		if req != nil && !req.IsCall() && code != 0 {
			// Notifications do not receive replies.
			continue
		}
		if code == 0 {
			return req, nil
		}
		// Invalid JSON and unrecognizable envelopes have no usable request ID.
		var id any
		if req != nil {
			id = req.ID.Raw()
		}
		c.writes.Lock()
		err := json.NewEncoder(c.out).Encode(struct {
			Version string         `json:"jsonrpc"`
			ID      any            `json:"id"`
			Error   *jsonrpc.Error `json:"error"`
		}{"2.0", id, safeError(code)})
		c.writes.Unlock()
		if err != nil {
			return nil, err
		}
	}
	if err := c.lines.Err(); err != nil {
		return nil, err
	}
	return nil, io.EOF
}

func decode(line []byte) (*jsonrpc.Request, int64) {
	if !utf8.Valid(line) || !json.Valid(line) {
		return nil, jsonrpc.CodeParseError
	}
	fields, ok := object(line)
	if !ok || fields["method"] == nil || fields["jsonrpc"] == nil {
		return nil, jsonrpc.CodeInvalidRequest
	}
	for key := range fields {
		switch key {
		case "method", "params", "jsonrpc", "id":
		default:
			return nil, jsonrpc.CodeInvalidRequest
		}
	}
	msg, err := jsonrpc.DecodeMessage(line)
	req, ok := msg.(*jsonrpc.Request)
	if err != nil || !ok || req.Method == "" || (fields["id"] != nil && !req.IsCall()) {
		return nil, jsonrpc.CodeInvalidRequest
	}
	// The SDK also implements optional methods even when they are not
	// advertised. Keep the application surface limited to the two tool RPCs.
	switch req.Method {
	case "notifications/initialized", "notifications/cancelled", "notifications/progress", "notifications/roots/list_changed":
		if req.IsCall() {
			return req, jsonrpc.CodeInvalidRequest
		}
	case "server/discover", "initialize", "ping", "tools/list", "tools/call":
		if !req.IsCall() {
			return req, jsonrpc.CodeInvalidRequest
		}
	default:
		return req, jsonrpc.CodeMethodNotFound
	}
	if req.Method == "tools/call" {
		params, ok := object(req.Params)
		if !ok || params["name"] == nil {
			return req, jsonrpc.CodeInvalidParams
		}
		for k := range params {
			switch k {
			case "name", "arguments", "_meta", "inputResponses", "requestState":
			default:
				return req, jsonrpc.CodeInvalidParams
			}
		}
	}
	return req, 0
}

func safeError(code int64) *jsonrpc.Error {
	return &jsonrpc.Error{Code: code, Message: "Request failed."}
}

func (c *connection) Write(ctx context.Context, msg jsonrpc.Message) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	// SDK error strings and data may contain caller input. Retain only the
	// correlation ID and protocol code, never a partial result or nested cause.
	if r, ok := msg.(*jsonrpc.Response); ok && r.Error != nil {
		code := int64(jsonrpc.CodeInternalError)
		var wire *jsonrpc.Error
		if errors.As(r.Error, &wire) {
			code = wire.Code
		}
		msg = &jsonrpc.Response{ID: r.ID, Error: safeError(code)}
	}
	data, err := jsonrpc.EncodeMessage(msg)
	if err != nil {
		return err
	}
	c.writes.Lock()
	defer c.writes.Unlock()
	_, err = c.out.Write(append(data, '\n'))
	return err
}
