package cli

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
)

func TestGuidedHandoffBoundary(t *testing.T) {
	for _, tc := range []struct {
		name                                string
		state                               handoffState
		cancelBeforeClaim, cancelAfterClaim bool
		want                                reviewOutput
	}{
		{"interrupt before claim", waiting, true, false, refused(130)},
		{"interrupt after claim before commit", waiting, false, true, refused(130)},
		{"sink confirmed cancellation", cancelledBeforeCommit, false, false, refused(130)},
		{"still awaiting verification", waiting, false, false, reviewOutput{Exit: awaitingVerification}},
		{"interrupt after durable intent", recoveryRequired, false, true, refused(7)},
		{"unknown state with interrupt", 0, false, true, refused(7)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			r := prepareReview(t, "2", "D", "A", "2")
			var saved intent
			r.host.offer = func(i intent) handoffState {
				if saved != nil {
					t.Fatal("second offer")
				}
				saved = i
				if tc.cancelBeforeClaim {
					cancel()
				}
				if _, ok := i(); ok == tc.cancelBeforeClaim {
					t.Fatal("incorrect claim outcome")
				}
				if tc.cancelAfterClaim {
					cancel()
				}
				return tc.state
			}
			got := runReview(ctx, r.input, r.host)
			if got != tc.want || saved == nil || r.restored != 1 {
				t.Fatalf("got %+v, restore count %d", got, r.restored)
			}
			if _, ok := saved(); ok {
				t.Fatal("authority survived handoff")
			}
		})
	}
}

func TestGuidedConcurrentClaims(t *testing.T) {
	var claims atomic.Int32
	out := handoff(t.Context(), func(i intent) handoffState {
		start := make(chan struct{})
		var wg sync.WaitGroup
		for range 32 {
			wg.Go(func() {
				<-start
				if _, ok := i(); ok {
					claims.Add(1)
				}
			})
		}
		close(start)
		wg.Wait()
		return waiting
	}, boundReview{})
	if claims.Load() != 1 || out.Exit != awaitingVerification {
		t.Fatalf("claims %d exit %d", claims.Load(), out.Exit)
	}
}
