//go:build darwin || linux

package mcp_test

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/jsonschema-go/jsonschema"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile("../../../docs/bootstrap/" + name)
	check(t, err)
	return b
}

func parse(t *testing.T, b []byte) any {
	t.Helper()
	var v any
	check(t, json.Unmarshal(b, &v))
	return v
}

func equal(t *testing.T, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func buildForge(t *testing.T) string {
	bin := filepath.Join(t.TempDir(), "forge")
	build := exec.CommandContext(t.Context(), "go", "build", "-o", bin, "../../../cmd/thingstead-forge")
	build.Env = append(os.Environ(), "GOTOOLCHAIN=local", "GOPROXY=off", "GOWORK=off")
	if b, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v %s", err, b)
	}
	return bin
}

func resultSchema(t *testing.T) *jsonschema.Resolved {
	var schema jsonschema.Schema
	check(t, json.Unmarshal(read(t, "sf-04/result.schema.json"), &schema))
	resolved, err := schema.Resolve(nil)
	check(t, err)
	return resolved
}

func toolDefinition(t *testing.T) any {
	definition := parse(t, read(t, "sf-06/tool-definition.json")).(map[string]any)
	definition["inputSchema"] = parse(t, read(t, "sf-06/tool-input.schema.json"))
	definition["outputSchema"] = parse(t, read(t, "sf-04/result.schema.json"))
	return definition
}

func invalidArguments() []string {
	return []string{`{}`,
		`null`,
		`[]`,
		`{"subject":null}`,
		`{"Subject":"git-shelf"}`,
		`{"subject":"A"}`,
		`{"subject":"git-shelf\n"}`,
		`{"subject":"` + strings.Repeat("a", 64) + `"}`,
		`{"subject":"CANARY","subject":"git-shelf"}`,
		`{"subject":"git-shelf","\u0073ubject":"git-shelf"}`}
}

func TestStdio(t *testing.T) {
	bin := buildForge(t)
	t.Run("launch", func(t *testing.T) { launch(t, bin) })
	var fixtures []struct{ ID, Formula string }
	check(t, json.Unmarshal(read(t, "sf-04/cases.json"), &fixtures))
	formulas := map[string]string{}
	for _, f := range fixtures {
		formulas[f.ID] = f.Formula
	}
	resolved := resultSchema(t)
	for _, version := range []string{"2026-07-28", "2025-11-25"} {
		t.Run(version, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
			defer cancel()
			root := t.TempDir()
			formula := filepath.Join(root, "tap", "Formula", "git-shelf.rb")
			check(t, os.MkdirAll(filepath.Dir(formula), 0700))
			check(t, os.Mkdir(filepath.Join(root, "app"), 0700))
			args := []string{"git-shelf", "--repo", "git-shelf=" + root + "/app", "--repo", "homebrew-tap=" + root + "/tap", "--source", "Thingstead/git-shelf"}
			if version == "2025-11-25" {
				args[2], args[4] = args[4], args[2]
			}
			serve := append([]string{"mcp", "serve"}, args...)
			check(t, os.WriteFile(formula, []byte(formulas["matching"]), 0600))
			cmd := exec.CommandContext(ctx, bin, serve...)
			cmd.Dir = root
			var diag bytes.Buffer
			cmd.Stderr = &diag
			client := sdk.NewClient(&sdk.Implementation{Name: "test", Version: "1"}, nil)
			session, err := client.Connect(ctx, &sdk.CommandTransport{Command: cmd}, &sdk.ClientSessionOptions{ProtocolVersion: version})
			check(t, err)
			defer func() {
				check(t, session.Close())
				equal(t, cmd.ProcessState.ExitCode(), 0)
				equal(t, diag.String(), "")
			}()
			init := session.InitializeResult()
			equal(t, init.ProtocolVersion, version)
			caps, err := json.Marshal(init.Capabilities)
			check(t, err)
			equal(t, parse(t, caps), parse(t, []byte(`{"tools":{}}`)))
			list, err := session.ListTools(ctx, nil)
			check(t, err)
			equal(t, list.NextCursor, "")
			equal(t, len(list.Tools), 1)
			got, err := json.Marshal(list.Tools[0])
			check(t, err)
			equal(t, parse(t, got), toolDefinition(t))
			call := func(args string) *sdk.CallToolResult {
				t.Helper()
				r, err := session.CallTool(ctx, &sdk.CallToolParams{Name: "forge_explain", Arguments: json.RawMessage(args), Meta: sdk.Meta{"roots": []string{"CANARY"}}})
				check(t, err)
				equal(t, len(r.Content), 1)
				return r
			}
			reject := func(args, msg string) {
				t.Helper()
				r := call(args)
				equal(t, r.IsError, true)
				equal(t, r.StructuredContent, nil)
				equal(t, r.Content[0].(*sdk.TextContent).Text, msg)
			}
			const valid = `{"subject":"git-shelf"}`
			golden := parse(t, read(t, "sf-04/matched.json"))
			parity := func(want any) {
				t.Helper()
				cli := exec.CommandContext(ctx, bin, append(append([]string{"explain"}, args...), "--format", "json")...)
				cli.Dir = root
				var stderr bytes.Buffer
				cli.Stderr = &stderr
				b, err := cli.Output()
				check(t, err)
				equal(t, stderr.String(), "")
				r := call(valid)
				equal(t, r.IsError, false)
				// The SDK preserves numbers as json.Number. Validate the wire value.
				data, err := json.Marshal(r.StructuredContent)
				check(t, err)
				r.StructuredContent = parse(t, data)
				check(t, resolved.Validate(r.StructuredContent))
				equal(t, r.StructuredContent, parse(t, b))
				equal(t, parse(t, []byte(r.Content[0].(*sdk.TextContent).Text)), r.StructuredContent)
				if want != nil {
					equal(t, r.StructuredContent, want)
				}
			}
			parity(golden)
			for _, a := range invalidArguments() {
				reject(a, "Invalid arguments.")
			}
			for _, key := range []string{"path", "roots", "repo", "source"} {
				reject(fmt.Sprintf(`{"subject":"git-shelf","%s":"CANARY"}`, key), "Invalid arguments.")
			}
			for _, name := range []string{"homebrew-tap", "private-service", "ghost"} {
				reject(fmt.Sprintf(`{"subject":"%s"}`, name), "Explanation unavailable.")
			}
			_, err = session.CallTool(ctx, &sdk.CallToolParams{Name: "forge_write_CANARY", Arguments: map[string]string{"path": "CANARY"}})
			if err == nil || strings.Contains(err.Error(), "CANARY") {
				t.Fatalf("unknown tool: %v", err)
			}
			parity(golden)
			for _, name := range []string{"other-owner", "missing", "matching", "dynamic"} {
				if name == "missing" {
					check(t, os.Remove(formula))
				} else {
					check(t, os.WriteFile(formula, []byte(formulas[name]), 0600))
				}
				parity(nil)
			}
			shifted := "\n" + formulas["matching"]
			check(t, os.WriteFile(formula, []byte(shifted), 0600))
			shiftedGolden := bytes.Replace(read(t, "sf-04/matched.json"), []byte(`"line": 2`), []byte(`"line": 3`), 1)
			shiftedGolden = bytes.Replace(shiftedGolden, fmt.Appendf(nil, "%x", sha256.Sum256([]byte(formulas["matching"]))), fmt.Appendf(nil, "%x", sha256.Sum256([]byte(shifted))), 1)
			parity(parse(t, shiftedGolden))
			check(t, os.WriteFile(formula, bytes.Repeat([]byte{'x'}, 65537), 0600))
			reject(valid, "Explanation unavailable.")
			check(t, os.Rename(root+"/app", root+"/old"))
			check(t, os.Mkdir(root+"/app", 0700))
			check(t, os.WriteFile(formula, []byte(formulas["matching"]), 0600))
			reject(valid, "Explanation unavailable.")
			if version == "2026-07-28" {
				rawFrames(t, bin, serve)
			}
		})
	}
}

const meta = `{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientInfo":{"name":"test","version":"1"},"io.modelcontextprotocol/clientCapabilities":{}}`

func rawFrames(t *testing.T, bin string, args []string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	in, err := cmd.StdinPipe()
	check(t, err)
	out, err := cmd.StdoutPipe()
	check(t, err)
	check(t, cmd.Start())
	lines := bufio.NewScanner(out)

	// Neither an unknown notification nor an ID-less tool request gets a
	// response. A stray frame would displace the parse error below.
	for _, notice := range []string{
		`{"jsonrpc":"2.0","method":"notifications/CANARY","params":{}}`,
		`{"jsonrpc":"2.0","method":"tools/call","params":{"_meta":` + meta + `,"name":"forge_explain","arguments":{"subject":"git-shelf"}}}`,
	} {
		_, err := fmt.Fprintln(in, notice)
		check(t, err)
	}
	for _, test := range []struct {
		frame string
		code  int
	}{
		{`{"jsonrpc":"2.0","method":"CANARY"`, -32700},
		{`{"jsonrpc":"CANARY","method":"tools/list","id":1}`, -32600},
		{`{"jsonrpc":"2.0","method":"tools/call","id":2,"params":{"_meta":` + meta + `,"name":"CANARY","arguments":{}}}`, -32602},
		{`{"jsonrpc":"2.0","method":"resources/list","id":4,"params":{"_meta":` + meta + `}}`, -32601},
		{`{"jsonrpc":"2.0","method":"server/discover","id":3,"params":{"_meta":` + meta + `}}`, 0},
	} {
		_, err := fmt.Fprintln(in, test.frame)
		check(t, err)
		if !lines.Scan() || strings.Contains(lines.Text(), "CANARY") {
			t.Fatalf("bad frame %q", lines.Text())
		}
		frame := parse(t, lines.Bytes()).(map[string]any)
		equal(t, frame["jsonrpc"], "2.0")
		if test.code != 0 {
			equal(t, frame["result"], nil)
			equal(t, frame["error"].(map[string]any)["code"], float64(test.code))
		} else if frame["result"] == nil {
			t.Fatalf("discovery: %v", frame)
		}
	}
	check(t, in.Close())
	if lines.Scan() {
		t.Fatal("extra frame")
	}
	check(t, lines.Err())
	check(t, cmd.Wait())
	equal(t, stderr.String(), "")
}

func launch(t *testing.T, bin string) {
	root := t.TempDir()
	check(t, os.Mkdir(root+"/app", 0700))
	check(t, os.Mkdir(root+"/tap", 0700))
	base := []string{"mcp", "serve", "git-shelf", "--repo", "git-shelf=app", "--repo", "homebrew-tap=tap", "--source", "Thingstead/git-shelf"}
	for _, tc := range []struct {
		args []string
		exit int
	}{
		{base, 0},
		{[]string{"mcp", "serve", "--help"}, 0},
		{append(base, "--format", "json"), 2},
		{append(base, "--source", "CANARY"), 2},
		{append(base, "CANARY"), 2},
		{append(base, "--"), 2},
		{base[:7], 2},
		{append(base[:6:6], "homebrew-tap=CANARY", "--source", "Thingstead/git-shelf"), 3},
	} {
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		cmd := exec.CommandContext(ctx, bin, tc.args...)
		cmd.Dir = root
		var out, diag bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &diag
		err := cmd.Run()
		cancel()
		if cmd.ProcessState == nil {
			t.Fatal(err)
		}
		equal(t, cmd.ProcessState.ExitCode(), tc.exit)
		if tc.args[len(tc.args)-1] == "--help" {
			equal(t, strings.HasPrefix(out.String(), "Usage: thingstead-forge mcp serve"), true)
		} else {
			equal(t, out.String(), "")
		}
		equal(t, diag.Len() > 0, tc.exit != 0)
		if strings.Contains(diag.String(), "CANARY") || strings.Contains(diag.String(), root) {
			t.Fatal("startup diagnostics exposed input")
		}
	}
}
