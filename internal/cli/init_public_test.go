//go:build darwin || linux

package cli

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/Thingstead/thingstead-forge/internal/onboarding"
	"github.com/Thingstead/thingstead-forge/internal/review"
)

func publicPreview(t *testing.T, want int, args ...string) string {
	t.Helper()
	var out, diag bytes.Buffer
	code := Run(append([]string{"init"}, args...), &out, &diag)
	if code != want {
		t.Fatalf("exit %d want %d, stderr %q", code, want, diag.String())
	}
	if code == 0 || code == 5 {
		if diag.Len() != 0 {
			t.Fatal("unexpected diagnostics")
		}
	} else if out.Len() != 0 || diag.String() != refused(code).Stderr {
		t.Fatal("unexpected failure streams")
	}
	return out.String()
}

func TestPublicInit(t *testing.T) {
	root := planFixture(t, false)
	t.Chdir(root)
	before := snapshot(t, root)
	var previous review.Plan
	for _, dest := range []string{".", "dest"} {
		args := []string{"--workspace", dest, "--name", "demo", "--repo", "demo/app=app", "--repo", "demo/api=api"}
		wire := publicPreview(t, 5, append(args, "--format", "json")...)
		if strings.Count(wire, "\n") != 1 || !strings.HasSuffix(wire, "\n") || strings.Contains(wire, root) {
			t.Fatal("unsafe JSON envelope")
		}
		var plan review.Plan
		check(t, json.Unmarshal([]byte(wire), &plan))
		if plan.Readiness.Local != "unknown" || plan.Readiness.Deployment != "unknown" || plan.Outcome != "needs_decision" || len(plan.Decisions) != 2 || plan.Decisions[1].Effective != nil {
			t.Fatal(wire)
		}
		args[5], args[7] = args[7], args[5]
		if publicPreview(t, 5, append(args, "--format", "json")...) != wire || !strings.HasSuffix(publicPreview(t, 5, args...), wire) {
			t.Fatal("order or text mismatch")
		}
		if dest == "dest" && (previous.Layout == plan.Layout || previous.InputsDigest != plan.InputsDigest) {
			t.Fatal("layout mismatch")
		}
		previous = plan
	}
	if !reflect.DeepEqual(before, snapshot(t, root)) {
		t.Fatal("workspace changed")
	}
}

func TestPublicManagers(t *testing.T) {
	for lock, manager := range map[string]string{"package-lock.json": "npm", "pnpm-lock.yaml": "pnpm", "yarn.lock": "yarn", "bun.lock": "bun"} {
		t.Run(manager, func(t *testing.T) {
			root := t.TempDir()
			dir := filepath.Join(root, "app")
			check(t, os.Mkdir(dir, 0700))
			check(t, os.WriteFile(filepath.Join(dir, "package.json"), []byte("{}"), 0600))
			check(t, os.WriteFile(filepath.Join(dir, lock), nil, 0600))
			out := publicPreview(t, 0, "--name", "demo", "--workspace", root, "--repo", "demo/app="+dir, "--format", "json")
			var plan review.Plan
			check(t, json.Unmarshal([]byte(out), &plan))
			if plan.Outcome != "planned" || len(plan.Changes) != 3 || len(plan.Decisions) != 1 || plan.Decisions[0].Effective == nil || *plan.Decisions[0].Effective != manager {
				t.Fatal(out)
			}
		})
	}
}

func TestPublicInitRefusal(t *testing.T) {
	root := planFixture(t, false)
	args := []string{"--name", "demo", "--workspace", root, "--repo", "demo/app=" + filepath.Join(root, "app")}
	for _, bad := range [][]string{nil, {"--format", "json"}, append(args, "--apply"), append(args, "--plan", "unsafe"), append(args, "--repo", "demo/app=secret")} {
		publicPreview(t, 2, bad...)
	}
	check(t, os.Mkdir(filepath.Join(root, ".tforge"), 0700))
	publicPreview(t, 3, args...)
}

func TestPublicInitResourceBoundary(t *testing.T) {
	root := planFixture(t, false)
	in := planInput(t, root, ".")
	for name, change := range map[string]func(*onboarding.Resources){
		"substitute policy and digest": func(r *onboarding.Resources) {
			r.AllowedNode = []string{"npm"}
			r.PolicyDigest = fmt.Sprintf("%x", sha256.Sum256([]byte(`{"allowed":["npm"],"version":"1"}`)))
		},
		"alter allowed managers": func(r *onboarding.Resources) { r.AllowedNode[0] = "npm" },
		"inject routes":          func(r *onboarding.Resources) { r.Routes = initResources().Routes },
		"inject workers":         func(r *onboarding.Resources) { r.Workers = initResources().Workers },
		"inject observations":    func(r *onboarding.Resources) { r.Proofs = initResources().Proofs },
	} {
		t.Run(name, func(t *testing.T) {
			r := onboarding.BuiltinResources()
			change(&r)
			got := runInitPreview(t.Context(), in, reviewHost{}, func() onboarding.Resources { return r })
			if got != refused(4) {
				t.Fatal("unexpected resource accepted")
			}
		})
	}
	if got := runInitPreview(t.Context(), in, reviewHost{}, onboarding.BuiltinResources); got.Exit != 5 {
		t.Fatal("built-in policy mutated across invocations")
	}
}

func TestPublicInitHelp(t *testing.T) {
	for _, flag := range []string{"--help", "-h"} {
		if publicPreview(t, 0, flag) != initUsage+"\n" {
			t.Fatal("init help")
		}
		var out, diag bytes.Buffer
		if Run([]string{flag}, &out, &diag) != 0 || diag.Len() != 0 || strings.Count(out.String(), initUsage) != 1 {
			t.Fatal("global help")
		}
	}
}

type initFailedWriter struct{ err error }

func (w initFailedWriter) Write(p []byte) (int, error) {
	if w.err != nil {
		return 0, w.err
	}
	return len(p) - 1, nil
}

func TestPublicInitHelpWriteFailure(t *testing.T) {
	for _, flag := range []string{"--help", "-h"} {
		for _, err := range []error{fmt.Errorf("private writer detail"), nil} {
			var diag bytes.Buffer
			code := Run([]string{"init", flag}, initFailedWriter{err}, &diag)
			if code != 3 || diag.String() != "unsafe_or_unreadable\n" {
				t.Errorf("%s writer error %v: exit %d, stderr %q", flag, err, code, diag.String())
			}
		}
	}
}

func TestPublicInitMissingDirectory(t *testing.T) {
	root := planFixture(t, false)
	gone := t.TempDir()
	t.Chdir(gone)
	check(t, os.Remove(gone))
	publicPreview(t, 2, "--apply")
	publicPreview(t, 2, "--workspace", ".", "--name", "BAD", "--repo", "app=app")
	publicPreview(t, 2, "--workspace", ".", "--name", "demo", "--repo", "app=app", "--repo", "app=other")
	publicPreview(t, 2, "--workspace", ".", "--name", "demo", "--repo", "app=../app")
	publicPreview(t, 0, "--help")
	publicPreview(t, 3, "--workspace", ".", "--name", "demo", "--repo", "app=app", "--format", "json")
	publicPreview(t, 5, "--workspace", root, "--name", "demo", "--repo", "demo/app="+filepath.Join(root, "app"), "--format", "json")
}
