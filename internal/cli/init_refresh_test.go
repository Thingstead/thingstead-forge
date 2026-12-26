//go:build darwin || linux

package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Thingstead/thingstead-forge/internal/onboarding"
	"github.com/Thingstead/thingstead-forge/internal/ravn/readiness"
)

// The three observations are inspection, manager replan and deliberate finish.
func exerciseRefresh(t *testing.T, root string, want, observations int, refresh func(int, *onboarding.Resources)) (string, string) {
	t.Helper()
	in := planInput(t, root, ".")
	in.InputTTY, in.OutputTTY = true, true
	host := prepareReview(t, "2", "2", "D", "A", "2")
	calls := 0
	out := runInitPreview(t.Context(), in, host.host, func() onboarding.Resources {
		calls++
		r := initResources()
		refresh(calls, &r)
		return r
	})
	if out.Exit != want || len(host.offers) != 0 || host.restored != 1 || calls != observations {
		t.Fatalf("exit %d, expected %d, calls %d, offers %d, restores %d", out.Exit, want, calls, len(host.offers), host.restored)
	}
	if want != 0 && out != refused(want) {
		t.Fatal("unexpected failure output")
	}
	return out.Stdout, strings.Join(host.frames, "\n")
}

func TestInitGoRefresh(t *testing.T) {
	original, _ := exerciseRefresh(t, planFixture(t, false), 0, 3, func(int, *onboarding.Resources) {})
	for _, tc := range []struct {
		name, initial, change string
		at, want              int
	}{
		{"workspace bytes", "go.work", "go.work", 3, 6},
		{"workspace at replan", "go.work", "go.work", 2, 6},
		{"add sum", "", "go.sum", 3, 6},
		{"remove sum", "go.sum", "", 3, 6},
		{"move sum to sibling", "go.sum", "../api/go.sum", 3, 6},
		{"sum content is not evidence", "go.sum", "go.sum", 3, 0},
		{"unchanged workspace", "go.work", "go.work", 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := planFixture(t, false)
			write := func(name, body string) {
				if err := os.WriteFile(filepath.Join(root, "app", name), []byte(body), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if tc.initial != "" {
				write(tc.initial, "go 1.26\n")
			}
			observations := 3
			if tc.at == 2 {
				observations = 2
			}
			out, _ := exerciseRefresh(t, root, tc.want, observations, func(call int, _ *onboarding.Resources) {
				if call != tc.at {
					return
				}
				if tc.initial != "" && tc.change != tc.initial {
					if err := os.Remove(filepath.Join(root, "app", tc.initial)); err != nil {
						t.Fatal(err)
					}
				}
				if tc.change != "" {
					write(tc.change, "go 1.25\n")
				}
			})
			if tc.want == 0 && tc.initial == "go.work" {
				// The workspace-marker-only diagnostic already contributes to the plan.
				// Vary only the local digest between two otherwise identical sessions.
				write(tc.initial, "go 1.25\n")
				other, _ := exerciseRefresh(t, root, 0, 3, func(int, *onboarding.Resources) {})
				if out != other {
					t.Fatal("workspace marker digest leaked into portable plan")
				}
			} else if tc.want == 0 && out != original {
				t.Fatal("local evidence changed portable preview")
			}
		})
	}
}

func TestInitProofClock(t *testing.T) {
	for _, tc := range []struct {
		name               string
		ticks              [3]int64
		want, observations int
	}{
		{"regress at finish", [3]int64{100, 101, 100}, 6, 3},
		{"regress at replan", [3]int64{101, 100, 101}, 6, 2},
		{"equal", [3]int64{100, 100, 100}, 0, 3},
		{"forward", [3]int64{100, 101, 102}, 0, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			exerciseRefresh(t, planFixture(t, false), tc.want, tc.observations, func(call int, r *onboarding.Resources) {
				r.Proofs.Now = tc.ticks[call-1]
				for k, v := range r.Proofs.Observations {
					v.CheckedAt = r.Proofs.Now
					r.Proofs.Observations[k] = v
				}
			})
		})
	}
}

func TestInitExpiryExplanation(t *testing.T) {
	for _, mode := range []string{"expired", "revoked", "busy", "local only", "changed at finish"} {
		t.Run(mode, func(t *testing.T) {
			want := 0
			if mode == "changed at finish" {
				want = 6
			}
			out, frames := exerciseRefresh(t, planFixture(t, false), want, 3, func(call int, r *onboarding.Resources) {
				if mode == "expired" || mode == "changed at finish" && call < 3 {
					return
				}
				route := &r.Routes[1]
				proof := route.Claims[readiness.Isolation]
				proof.Expires = 160
				route.Claims[readiness.Isolation] = proof
				obs := readiness.Observation{Authentic: true, Status: readiness.Current, CheckedAt: 100}
				switch mode {
				case "revoked", "changed at finish":
					obs.Status = readiness.Revoked
				case "busy":
					route.Policy.Capacity = readiness.Busy
				case "local only":
					r.Proofs.Now = 150
					obs.CheckedAt = 150
				}
				r.Proofs.Observations[proof] = obs
			})
			if strings.Contains(frames, "Deployment proof expired.") != (mode == "expired" || mode == "changed at finish") {
				t.Fatal("incorrect deployment explanation")
			}
			if strings.Contains(out, "expired") || strings.Contains(out, "observer") {
				t.Fatal("private explanation leaked")
			}
		})
	}
}
