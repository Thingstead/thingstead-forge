//go:build darwin || linux

package mcp_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os/exec"
	"testing"
	"time"
	"unicode/utf8"
)

// Check original frames before any SDK or map decoding can collapse duplicate
// keys. json.Valid also rejects trailing documents and incomplete values.
func strict(t *testing.T, data []byte) any {
	t.Helper()
	if !utf8.Valid(data) || !json.Valid(data) {
		t.Fatal("invalid JSON document")
	}
	d := json.NewDecoder(bytes.NewReader(data))
	token := func() json.Token { v, err := d.Token(); check(t, err); return v }
	var visit func()
	visit = func() {
		switch token() {
		case json.Delim('{'):
			seen := map[string]bool{}
			for d.More() {
				key := token().(string)
				if seen[key] {
					t.Fatal("duplicate JSON key")
				}
				seen[key] = true
				visit()
			}
			token()
		case json.Delim('['):
			for d.More() {
				visit()
			}
			token()
		}
	}
	visit()
	return parse(t, data)
}

type object = map[string]any

type pipeClient struct {
	t      *testing.T
	input  io.WriteCloser
	lines  *bufio.Scanner
	meta   object
	frames []any
}

// Use the unmodified JSON lines for this matrix. TestStdio exercises the SDK client.
func (w *workspace) connect(t *testing.T) *pipeClient {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	t.Cleanup(cancel)
	cmd := w.command(ctx, w.serve)
	var diag bytes.Buffer
	cmd.Stderr = &diag
	in, err := cmd.StdinPipe()
	check(t, err)
	out, err := cmd.StdoutPipe()
	check(t, err)
	check(t, cmd.Start())
	c := &pipeClient{t: t, input: in, lines: bufio.NewScanner(out), meta: parse(t, []byte(meta)).(object)}
	t.Cleanup(func() {
		if cmd.ProcessState == nil {
			cancel()
			_ = cmd.Wait()
		}
	})
	t.Cleanup(func() {
		timer := time.AfterFunc(5*time.Second, cancel)
		defer timer.Stop()
		check(t, in.Close())
		if c.lines.Scan() {
			t.Fatal("extra frame at shutdown")
		}
		check(t, c.lines.Err())
		check(t, cmd.Wait())
		equal(t, diag.String(), "")
	})
	if w.version == "2025-11-25" {
		c.meta = object{}
		init := c.rpc("initialize", `,"protocolVersion":"2025-11-25","clientInfo":{"name":"test","version":"1"},"capabilities":{}`)
		equal(t, init["protocolVersion"], w.version)
		equal(t, init["capabilities"], object{"tools": object{}})
		_, err = fmt.Fprintln(in, `{"jsonrpc":"2.0","method":"notifications/initialized","params":{}}`)
		check(t, err)
	} else {
		init := c.rpc("server/discover", "")
		equal(t, init["capabilities"], object{"tools": object{}})
	}
	list := c.rpc("tools/list", "")
	equal(t, list["tools"], []any{toolDefinition(t)})
	if cursor, ok := list["nextCursor"]; ok {
		equal(t, cursor, "")
	}
	return c
}

func (c *pipeClient) rpc(method, fields string) object {
	t := c.t
	id := len(c.frames) + 1
	metadata, err := json.Marshal(c.meta)
	check(t, err)
	_, err = fmt.Fprintf(c.input, `{"jsonrpc":"2.0","id":%d,"method":%q,"params":{"_meta":%s%s}}`+"\n", id, method, metadata, fields)
	check(t, err)
	if !c.lines.Scan() {
		t.Fatalf("missing %s response: %v", method, c.lines.Err())
	}
	data := c.lines.Bytes()
	if bytes.Contains(data, []byte("CANARY")) || bytes.Contains(data, []byte("private-service")) {
		t.Fatal("reflected input")
	}
	frame := strict(t, data).(object)
	equal(t, frame["jsonrpc"], "2.0")
	equal(t, frame["id"], float64(id))
	equal(t, len(frame), 3)
	c.frames = append(c.frames, frame)
	if e, ok := frame["error"]; ok {
		equal(t, e, object{"code": float64(-32602), "message": "Request failed."})
		return nil
	}
	// Preserve the full frame for twin comparisons. Strip only the modern
	// protocol fields from the copy used for application assertions.
	result := maps.Clone(frame["result"].(object))
	if c.meta["io.modelcontextprotocol/protocolVersion"] != nil && method == "tools/call" {
		equal(t, result["resultType"], "complete")
		equal(t, result["_meta"], object{"io.modelcontextprotocol/serverInfo": object{"name": "thingstead-forge", "version": "v1alpha1"}})
		delete(result, "resultType")
		delete(result, "_meta")
	}
	return result
}

const validSubject = `{"subject":"git-shelf"}`

func (c *pipeClient) call(args string) object {
	return c.rpc("tools/call", `,"name":"forge_explain","arguments":`+args)
}

func (c *pipeClient) reject(args, msg string) {
	equal(c.t, c.call(args), object{"isError": true, "content": []any{object{"type": "text", "text": msg}}})
}

func (w *workspace) command(ctx context.Context, args []string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, w.bin, args...)
	cmd.Dir = w.root
	cmd.Env = []string{"PATH=" + w.root + "/bin", "HOME=" + w.root}
	cmd.WaitDelay = time.Second
	return cmd
}

func (w *workspace) run(t *testing.T, args []string, exit int) any {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	cmd := w.command(ctx, args)
	var diag bytes.Buffer
	cmd.Stderr = &diag
	data, err := cmd.Output()
	if cmd.ProcessState == nil {
		t.Fatal(err)
	}
	equal(t, cmd.ProcessState.ExitCode(), exit)
	if exit == 0 {
		check(t, err)
		equal(t, diag.String(), "")
		return strict(t, data)
	}
	equal(t, len(data), 0)
	msg := "Cannot safely read the selected repositories or formula.\n"
	if exit == 2 {
		msg = "Usage: thingstead-forge explain SUBJECT --repo ID=PATH --repo ID=PATH --source OWNER/REPO [--format text|json]\n"
		if args[0] == "mcp" {
			msg = "Usage: thingstead-forge mcp serve SUBJECT --repo ID=PATH --repo ID=PATH --source OWNER/REPO\n"
		}
	}
	equal(t, diag.String(), msg)
	return nil
}
