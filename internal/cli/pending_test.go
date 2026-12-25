package cli

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Thingstead/thingstead-forge/internal/review"
)

func TestGuidedPendingCancellation(t *testing.T) {
	for _, tc := range []struct {
		stage, heading string
		keys           []string
	}{
		{"inspect", "Waiting for inspection results.", []string{"2"}},
		{"replan", "Refreshing review", []string{"2", "2"}},
		{"confirm", "Rechecking before write", []string{"2", "D", "A", "2"}},
	} {
		for _, key := range []string{"Esc", "Ctrl+C"} {
			t.Run(tc.stage+"/"+key, func(t *testing.T) {
				r := prepareReview(t, tc.keys...)
				r.host.width = 32
				ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
				defer cancel()
				started, joined := make(chan struct{}), make(chan struct{})
				sawFrame, stopped := false, false
				r.host.pending = func(frame string, onKey func(string)) (func() error, error) {
					if !strings.Contains(frame, tc.heading) {
						return func() error { return nil }, nil
					}
					if !strings.Contains(frame, "Esc or Ctrl+C   Cancel") {
						t.Fatal(frame)
					}
					sawFrame = true
					// Deliver the host key only once the observer is blocked.
					go func() {
						defer close(joined)
						select {
						case <-started:
							onKey(key)
						case <-ctx.Done():
						}
					}()
					return func() error { <-joined; stopped = true; return nil }, nil
				}
				r.host.observe = func(wait context.Context, _ review.Scope, sel selection) projection {
					if sawFrame {
						close(started)
						<-wait.Done()
						return projection{}
					}
					return proposalFixture(t, tc.stage == "replan" && sel.Manager == "")
				}
				restore := r.host.enter
				r.host.enter = func() (func(), error) {
					f, err := restore()
					return func() {
						if !stopped {
							t.Error("listener active at restoration")
						}
						f()
					}, err
				}
				out := runReview(ctx, r.input, r.host)
				if ctx.Err() != nil || out.Exit != 130 || out.Stdout != "" || !stopped || r.restored != 1 || len(r.offers) != 0 || len(r.keys) != 0 {
					t.Fatalf("exit %d, stopped %t, restored %d", out.Exit, stopped, r.restored)
				}
			})
		}
	}
}

func TestGuidedPendingIsolation(t *testing.T) {
	r := prepareReview(t, "2", "2", "D", "A", "2")
	var prior func(string)
	stops := 0
	r.host.pending = func(frame string, onKey func(string)) (func() error, error) {
		if prior != nil {
			prior("Esc")
		}
		onKey("Enter")
		r.pendingFrames = append(r.pendingFrames, frame)
		prior = onKey
		return func() error { stops++; return nil }, nil
	}
	r.host.observe = func(_ context.Context, _ review.Scope, a selection) projection {
		return proposalFixture(t, a.Manager == "")
	}
	r.run(t, awaitingVerification)
	if len(r.pendingFrames) != 3 || stops != 3 || len(r.keys) != 0 || len(r.offers) != 1 {
		t.Fatal("waits and answers overlapped")
	}
	for _, jsonMode := range []bool{false, true} {
		auto := prepareReview(t)
		if jsonMode {
			auto.input.Format = "json"
		} else {
			auto.input.InputTTY = false
		}
		auto.run(t, 0)
		if len(auto.pendingFrames) != 0 {
			t.Fatal("preview opened interactive wait")
		}
	}
}

func TestGuidedPendingErrors(t *testing.T) {
	err := errors.New("private /demo")
	for _, stage := range []string{"setup", "teardown", "missing stop"} {
		t.Run(stage, func(t *testing.T) {
			r := prepareReview(t, "2", "D", "A", "2")
			stops := 0
			r.host.pending = func(frame string, _ func(string)) (func() error, error) {
				if !strings.Contains(frame, "Rechecking before write") {
					return func() error { return nil }, nil
				}
				stop := func() error {
					stops++
					if stage == "teardown" {
						return err
					}
					return nil
				}
				switch stage {
				case "setup":
					return stop, err
				case "missing stop":
					return nil, nil
				default:
					return stop, nil
				}
			}
			r.run(t, 3)
			if (stage != "missing stop" && stops != 1) || (stage != "teardown" && r.reads != 1) || r.restored != 1 {
				t.Fatal("unbalanced pending callback")
			}
		})
	}
}
