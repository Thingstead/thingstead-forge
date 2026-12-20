package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const initFrame = `{"jsonrpc":"2.0","id":"r1","method":"initialize","params":{"protocol":"steadkit/0.1","capability":"release.inspect"}}` + "\n"
const shutdown = `{"jsonrpc":"2.0","id":"r6","method":"shutdown","params":{}}` + "\n"

func TestUnavailable(t *testing.T) {
	for _, ref := range []string{"input-1", "input-99"} {
		req := fmt.Sprintf(`{"jsonrpc":"2.0","id":"r2","method":"invoke","params":{"capability":"release.inspect","inputRef":"%s","attempt":"a2"}}`, ref)
		var out bytes.Buffer
		err := session(strings.NewReader(initFrame+req+"\n"+shutdown), &out, func(string) (string, error) {
			t.Fatal("unbound reference reached file reader")
			return "", nil
		})
		if err != nil || !strings.Contains(out.String(), `"code":-32001`) {
			t.Fatalf("unavailable handle %s: %v", ref, err)
		}
	}
}

// TestReplay exchanges only fixed files in a trusted synthetic scratch root.
// The peer itself runs on byte streams in this process.
func TestReplay(t *testing.T) {
	dir := os.Getenv("SF09_REPLAY")
	if dir == "" {
		t.Skip("no replay requested")
	}
	if !filepath.IsAbs(dir) {
		t.Fatal("absolute scratch root required")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	input, err := root.Open("requests.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	output, err := root.OpenFile("replies.jsonl", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	result := serve(input, output, dir)
	if err := output.Close(); err != nil {
		t.Fatal(err)
	}
	status, err := root.OpenFile("status.txt", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	label := "ok"
	if result != nil {
		label = "protocol"
	}
	if _, err := fmt.Fprintln(status, label); err != nil {
		t.Fatal(err)
	}
	if err := status.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestMalformed(t *testing.T) {
	for _, req := range []string{
		strings.TrimSuffix(initFrame, "\n"), strings.TrimSuffix(initFrame, "\n") + "\r\n",
		"\xff\n", "[]\n",
		strings.Replace(initFrame, `"params":{`, `"params":{"protocol":"steadkit/0.1",`, 1),
		strings.Replace(initFrame, `"id":`, `"id":"r1","id":`, 1),
		strings.Replace(initFrame, `"initialize"`, `"publish"`, 1),
		strings.Replace(initFrame, `"r1"`, `"r1\n"`, 1),
		strings.Repeat(" ", 65537) + initFrame, shutdown, initFrame + initFrame,
	} {
		if serve(strings.NewReader(req), &bytes.Buffer{}, ".") == nil {
			t.Fatalf("accepted malformed request of size %d", len(req))
		}
	}
}
