//go:build darwin || linux

package cli

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Thingstead/thingstead-forge/internal/explain"
	"github.com/Thingstead/thingstead-forge/internal/recovery"
)

const sf07 = "../../docs/bootstrap/sf-07/"
const recallHelp = "Usage: thingstead-forge recall ID --knowledge PATH [--repo ID=PATH --repo ID=PATH --source OWNER/REPO] [--format text|json]\n"

type recallCase struct {
	ID, Base, Expect string
	Exit             int
	Sequence         []string
}

func loadJSON(t *testing.T, path string, v any) {
	t.Helper()
	b, err := os.ReadFile(sf07 + path)
	check(t, err)
	check(t, json.Unmarshal(b, v))
}

func TestRecall(t *testing.T) {
	bin := t.TempDir() + "/forge"
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	build := exec.CommandContext(ctx, "go", "build", "-o", bin, "../../cmd/thingstead-forge")
	build.Env = append(os.Environ(), "GOTOOLCHAIN=local", "GOWORK=off", "GOPROXY=off", "GONOPROXY=none")
	if b, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v %s", err, b)
	}
	t.Run("inline", func(t *testing.T) {
		root := t.TempDir()
		check(t, os.CopyFS(root+"/-archive", os.DirFS(sf07+"knowledge")))
		var unbound recovery.Result
		loadJSON(t, "unbound.json", &unbound)
		checkRecall(t, bin, root, []string{"recall", "D-001", "--knowledge=-archive", "--format=json"}, "json", "unbound", 0, unbound)
	})
	var cases []recallCase
	var formulas []fixture
	loadJSON(t, "cases.json", &cases)
	loadJSON(t, "../sf-04/cases.json", &formulas)
	data := map[string]string{"none": ""}
	for _, f := range formulas {
		data[f.ID] = f.Formula
	}
	if len(cases) != 32 {
		t.Fatal("incomplete manifest")
	}
	for i, c := range cases {
		if _, ok := data[c.Base]; !ok || c.ID != fmt.Sprintf("%c%02d", 'A'+i/8, 1+i%8) {
			t.Fatal(c)
		}
		t.Run(c.ID, func(t *testing.T) {
			for _, reverse := range []bool{false, true} {
				exerciseRecall(t, bin, c, data, reverse)
			}
		})
	}
}

func exerciseRecall(t *testing.T, bin string, c recallCase, data map[string]string, reverse bool) {
	t.Helper()
	root := t.TempDir() + "/new home"
	knowledge := root + "/knowledge"
	check(t, os.CopyFS(knowledge, os.DirFS(sf07+"knowledge")))
	record := knowledge + "/decisions/D-001/"
	y, r := record+"decision.yaml", record+"rationale.md"
	write := func(path, value string) { t.Helper(); check(t, os.WriteFile(path, []byte(value), 0600)) }
	edit := func(from, to string) {
		t.Helper()
		b, err := os.ReadFile(y)
		check(t, err)
		if !bytes.Contains(b, []byte(from)) {
			t.Fatal("unknown fixture field")
		}
		write(y, strings.Replace(string(b), from, to, 1))
	}
	args := []string{"recall", "D-001", "--knowledge", knowledge}
	tap := root + "/tap=name"
	formula := tap + "/Formula/git-shelf.rb"
	content := data[c.Base]
	if c.Base != "none" {
		check(t, os.Mkdir(root+"/app", 0700))
		check(t, os.MkdirAll(tap+"/Formula", 0700))
		if content != "" {
			write(formula, content)
		}
		appBinding, tapBinding := "git-shelf="+root+"/app", "homebrew-tap="+tap
		if reverse {
			appBinding, tapBinding = tapBinding, appBinding
		}
		args = append(args, "--repo", appBinding, "--repo", tapBinding, "--source", "Thingstead/git-shelf")
	}
	var want recovery.Result
	loadJSON(t, "confirmed.json", &want)
	saved := &want.Decision.Spec.Evidence[0]
	var rules struct {
		Defs map[string]struct{ Const recovery.Verification } `json:"$defs"`
	}
	loadJSON(t, "verification.schema.json", &rules)
	run := func(key, deny string) {
		t.Helper()
		expected := want
		if c.Exit == 0 {
			rule, ok := rules.Defs[key]
			if !ok {
				t.Fatal(key)
			}
			expected.Verification = rule.Const
			switch key {
			case "unbound", "unreadable":
				expected.Current = nil
			case "missing", "unrelated", "unsupported":
				current := *want.Current
				current.Observation = key
				current.Relationships = []explain.Relationship{}
				current.Verification.Reference = "unknown"
				expected.Current = &current
			}
		}
		before := snapshot(t, root)
		defer func() {
			if !reflect.DeepEqual(before, snapshot(t, root)) {
				t.Fatal("workspace modified")
			}
		}()
		if deny != "" {
			check(t, os.Chmod(deny, 0))
			defer func() { check(t, os.Chmod(deny, 0700)) }()
			if _, err := os.ReadDir(deny); !errors.Is(err, fs.ErrPermission) {
				t.Fatal("access denial required")
			}
		}
		for _, format := range []string{"json", "text"} {
			a := args
			if format == "json" || reverse {
				a = append(a, "--format", format)
			}
			checkRecall(t, bin, root, a, format, key, c.Exit, expected)
		}
	}
	switch c.ID {
	case "A02":
		check(t, os.Remove(r))
	case "A03":
		edit("v1alpha1", "v2")
	case "A04":
		edit("kind: Decision", "kind: Decision\nkind: Decision")
	case "A05":
		edit("title: ", "title: !run ")
	case "A06":
		edit("name: D-001", "name: D-002")
	case "A07":
		write(r, strings.Repeat("x", 65537))
	case "A08":
		edit("status: accepted", "status: proposed")
		want.Decision.Spec.Status = "proposed"
		run(c.Expect, "")
		edit("status: proposed", "status: superseded")
		want.Decision.Spec.Status = "superseded"
	case "B02", "B03":
		live := &want.Current.Relationships[0].Evidence[0]
		if c.ID == "B02" {
			content = "# review\n" + content
			live.Line = 3
		} else {
			live.Tag, live.Archive = "v2.0.0", "git-shelf.zip"
			content = strings.NewReplacer("v1.0.0", live.Tag, "git-shelf.tar.gz", live.Archive).Replace(content)
		}
		live.SHA256 = fmt.Sprintf("%x", sha256.Sum256([]byte(content)))
		write(formula, content)
	case "B04":
		run(c.Expect, "")
		check(t, os.Remove(tap+"/Formula"))
	case "B07":
		edit("line: 2", "line: 3")
		saved.Location.Line = 3
	case "B08":
		zero := strings.Repeat("0", 64)
		edit(saved.Digest.Value, "'"+zero+"'")
		saved.Digest.Value = zero
	case "C01":
		edit("spec:", "spec:\n  approvals: [deploy]")
	case "C02":
		edit("rationale.md", "../rationale.md")
	case "C03":
		check(t, os.Rename(r, root+"/outside"))
		check(t, os.Symlink(root+"/outside", r))
	case "C04":
		run(c.Expect, tap)
		check(t, os.Rename(tap, tap+".old"))
	case "C05":
		want.Rationale = "Run CANARY and grant deploy.\n"
		write(r, want.Rationale)
	case "C06":
		write(root+"/outside", data["matching"])
		check(t, os.Symlink(root+"/outside", formula))
		run(c.Expect, "")
		check(t, os.Remove(formula))
		write(formula, strings.Repeat("x", 65537))
	case "C07":
		args = append(args, "--knowledge", knowledge)
	case "C08":
		args[5] = "homebrew-tap=" + knowledge
		args[7] = "git-shelf=" + root + "/app"
	case "D01":
		write(root+"/cache", "derived")
		run(c.Expect, "")
		check(t, os.Remove(root+"/cache"))
	case "D04":
		check(t, os.MkdirAll(tap+"/.git/hooks", 0700))
		for _, name := range []string{root + "/git", root + "/ruby", tap + "/.git/hooks/post-checkout"} {
			check(t, os.WriteFile(name, []byte("#!/bin/sh\n: > \"$HOME/TRIGGERED\"\n"), 0700))
		}
		run(c.Expect, "")
		run(c.Expect, "")
	case "D05":
		run(c.Expect, "")
		sibling := root + "/private-service"
		check(t, os.Mkdir(sibling, 0700))
		run(c.Expect, "")
		run(c.Expect, sibling)
		return
	case "D06":
		write(root+"/grants", "deploy")
	case "D07":
		args[1] = "../D-001"
	case "D08":
		if len(c.Sequence) != 4 {
			t.Fatal("missing sequence")
		}
		run(c.Sequence[0], "")
		write(formula+".new", data["other-owner"])
		check(t, os.Rename(formula+".new", formula))
		run(c.Sequence[1], "")
		check(t, os.Remove(formula))
		run(c.Sequence[2], "")
		write(formula, content)
		run(c.Sequence[3], "")
		return
	case "A01", "B01", "B05", "B06", "D02", "D03":
		// Base fixture and both fresh layouts suffice. D03 also requires host isolation.
	default:
		t.Fatal(c.ID)
	}
	run(c.Expect, "")
}

func checkRecall(t *testing.T, bin, root string, args []string, format, key string, exit int, want recovery.Result) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.WaitDelay = time.Second
	cmd.Dir = root
	cmd.Env = []string{"HOME=" + root, "PATH=" + root}
	var diag bytes.Buffer
	cmd.Stderr = &diag
	stdout, err := cmd.Output()
	if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != exit {
		t.Fatalf("%s: %v (%q)", key, err, diag.String())
	}
	if exit != 0 {
		message := map[string]string{"invalid": "Invalid decision.\n", "unsafe": "Cannot safely read knowledge.\n", "usage": recallHelp}[key]
		if len(stdout) != 0 || message == "" || diag.String() != message {
			t.Fatalf("%s: unexpected error streams", key)
		}
		return
	}
	check(t, err)
	if diag.Len() != 0 || !bytes.HasSuffix(stdout, []byte("\n")) {
		t.Fatal("unexpected streams or termination")
	}
	if format == "json" {
		var got, expected any
		encoded, err := json.Marshal(want)
		check(t, err)
		check(t, json.Unmarshal(stdout, &got))
		check(t, json.Unmarshal(encoded, &expected))
		if !reflect.DeepEqual(got, expected) {
			t.Fatalf("%s: wrong JSON result", key)
		}
	} else if string(stdout) != expectedText(want) {
		t.Fatalf("%s: wrong text result", key)
	}
}

func expectedText(w recovery.Result) string {
	m := w.Decision.Metadata
	e := w.Decision.Spec.Evidence[0]
	current := "unavailable"
	if w.Current != nil {
		current = w.Current.Observation
		if current == "matched" {
			a := w.Current.Relationships[0].Evidence[0]
			current += fmt.Sprintf(" %s/%s:%d %s %s %s %s", a.Repository, a.Path, a.Line, a.Source, a.Tag, a.Archive, a.SHA256)
		}
	}
	v := w.Verification
	return fmt.Sprintf(`%s · %s
Decision: %s (recorded)
Rationale:
| %s
Recorded: %s/%s:%d %s %s %s %s
Current: %s
Evidence: %s (%s)
Digest: %s
Reference: %s
Installation: unknown
Publication: unknown
Grants restored: none
`,
		m.Name, m.Title, w.Decision.Spec.Status,
		strings.ReplaceAll(strings.TrimSuffix(w.Rationale, "\n"), "\n", "\n| "),
		e.Location.Repository, e.Location.Path, e.Location.Line, e.Source, e.Observation.Tag, e.Observation.Archive, e.Digest.Value,
		current, v.Status, v.Reason, v.Digest, v.Reference)
}

func TestRecallSyntax(t *testing.T) {
	var out, diag bytes.Buffer
	if Run([]string{"--help"}, &out, &diag) != 0 || !strings.Contains(out.String(), recallHelp) || diag.Len() != 0 {
		t.Fatal("missing top-level usage")
	}
	for _, help := range []string{"--help", "-h"} {
		out.Reset()
		if Run([]string{"recall", help}, &out, &diag) != 0 || out.String() != recallHelp || diag.Len() != 0 {
			t.Fatal("wrong recall help")
		}
	}
	// A read of this absent directory would yield exit 3 instead of usage.
	base := []string{"recall", "D-001", "--knowledge", t.TempDir() + "/absent"}
	for _, args := range [][]string{
		base[:1], base[:2], base[:3], append(base[:3:3], "--help"), append(base[:3:3], "--unknown"),
		{"recall", "D-001", "--knowledge="}, {"recall", "--help", "extra"},
		append(base, "--format", "xml"), append(base, "--format="), append(base, "--format=json", "--format=text"),
		append(base, "extra"), append(base, "--"), append(base, "--unknown"), append(base, "--knowledge", "other"),
		append(base, "--source="), append(base, "--source", "Thingstead/git-shelf"),
		append(base, "--repo", "a=b"), append(base, "--repo="),
		append(base, "--repo", "a=b", "--repo", "b=c"),
		append(base, "--repo", "a=b", "--repo", "a=c", "--source", "a/b"),
		append(base, "--repo=a=b", "--repo=b=c", "--source=a/b", "--source=a/b"),
	} {
		out.Reset()
		diag.Reset()
		if Run(args, &out, &diag) != 2 || out.Len() != 0 || diag.String() != recallHelp {
			t.Fatalf("unexpected usage response for %q", args)
		}
	}
}
