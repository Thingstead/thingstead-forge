// Package mcp exposes a single, launch-bound explanation over stdio.
package mcp

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"io"
	"log/slog"

	"github.com/Thingstead/thingstead-forge/internal/explain"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

//go:embed tool-definition.json
var definition []byte

//go:embed tool-input.schema.json
var input json.RawMessage

//go:embed result.schema.json
var output json.RawMessage

// Serve owns stdin for the duration of the session. Only protocol frames go to out.
func Serve(ctx context.Context, scope *explain.Scope, in io.ReadCloser, out io.Writer) error {
	var tool sdk.Tool
	if err := json.Unmarshal(definition, &tool); err != nil {
		return err
	}
	tool.InputSchema, tool.OutputSchema = input, output
	server := sdk.NewServer(&sdk.Implementation{Name: "thingstead-forge", Version: "v1alpha1"}, &sdk.ServerOptions{
		Logger:       slog.New(slog.DiscardHandler),
		Capabilities: &sdk.ServerCapabilities{Tools: &sdk.ToolCapabilities{}},
	})
	server.AddTool(&tool, func(_ context.Context, req *sdk.CallToolRequest) (*sdk.CallToolResult, error) {
		return call(scope, req.Params.Arguments), nil
	})
	return server.Run(ctx, stdio{in, out})
}

func failure(message string) *sdk.CallToolResult {
	return &sdk.CallToolResult{IsError: true, Content: []sdk.Content{&sdk.TextContent{Text: message}}}
}

func call(scope *explain.Scope, raw json.RawMessage) *sdk.CallToolResult {
	args, ok := object(raw)
	var subject string
	if !ok || len(args) != 1 || json.Unmarshal(args["subject"], &subject) != nil || subject == "" {
		return failure("Invalid arguments.")
	}
	result, err := scope.Query(subject)
	if errors.Is(err, explain.ErrInvalidQuery) {
		return failure("Invalid arguments.")
	}
	if err != nil {
		return failure("Explanation unavailable.")
	}
	data, err := json.Marshal(result)
	if err != nil {
		return failure("Explanation unavailable.")
	}
	return &sdk.CallToolResult{StructuredContent: result, Content: []sdk.Content{&sdk.TextContent{Text: string(data)}}}
}

// object checks a single JSON object without collapsing duplicate or escaped
// keys. Its input is one complete value from a validated frame.
func object(raw []byte) (map[string]json.RawMessage, bool) {
	d := json.NewDecoder(bytes.NewReader(raw))
	if t, err := d.Token(); err != nil || t != json.Delim('{') {
		return nil, false
	}
	fields := make(map[string]json.RawMessage)
	for d.More() {
		k, err := d.Token()
		key, ok := k.(string)
		var v json.RawMessage
		if err != nil || !ok || fields[key] != nil || d.Decode(&v) != nil {
			return nil, false
		}
		fields[key] = v
	}
	_, err := d.Token()
	return fields, err == nil
}
