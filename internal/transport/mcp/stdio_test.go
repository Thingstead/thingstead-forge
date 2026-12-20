package mcp

import (
	"context"
	"errors"
	"io"

	"testing"
	"testing/iotest"
	"time"
)

type brokenWriter struct{ err error }

func (w brokenWriter) Write([]byte) (int, error) { return 0, w.err }

func TestStreamFailures(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	broken := errors.New("broken pipe")
	if err := Serve(ctx, nil, io.NopCloser(iotest.ErrReader(broken)), io.Discard); !errors.Is(err, broken) {
		t.Fatalf("read failure: %v", err)
	}
	in, send := io.Pipe()
	defer send.Close()
	done := make(chan error, 1)
	go func() { done <- Serve(ctx, nil, in, brokenWriter{broken}) }()
	if _, err := io.WriteString(send, `{"jsonrpc":"2.0","id":1,"method":"ping"}`+"\n"); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		// The SDK closes the reader on write failure and may return that error first.
		if !errors.Is(err, broken) && !errors.Is(err, io.ErrClosedPipe) {
			t.Fatalf("write failure: %v", err)
		}
	case <-ctx.Done():
		t.Fatal("write failure did not stop the session")
	}
}

func TestNotificationsCannotDispatchTools(t *testing.T) {
	for _, frame := range []string{
		`{"jsonrpc":"2.0","method":"tools/call","params":{"name":"forge_explain","arguments":{"subject":"git-shelf"}}}`,
		`{"jsonrpc":"2.0","method":"notifications/unknown"}`,
	} {
		req, code := decode([]byte(frame))
		if req == nil || req.IsCall() || code == 0 {
			t.Fatalf("notification would be dispatched or answered: %s", frame)
		}
	}
}
