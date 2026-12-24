package terminal

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/Thingstead/thingstead-forge/internal/review"
)

func fixture(t *testing.T, name string, v any) {
	t.Helper()
	b, err := os.ReadFile("../../docs/bootstrap/m15-shared/" + name + ".json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		t.Fatal(err)
	}
}

func scope() review.Scope {
	return review.Scope{Name: "demo", Destination: "/demo", Bindings: []review.Binding{{ID: "demo/app", Root: "/demo/app"}, {ID: "demo/api", Root: "/demo/api"}}}
}

func selected(sc review.Scope) review.Session {
	state, _ := review.Reduce(review.Start(), review.Select{Scope: sc})
	return state
}

func screen(t *testing.T, returning bool) Screen {
	t.Helper()
	state := selected(scope())
	state, request := review.Reduce(state, review.Confirm{Prompt: state.View().Prompt, Inspect: true})
	x := review.Snapshot{Safe: true, Complete: true, Baseline: "fresh"}
	fixture(t, "inventory", &x)
	fixture(t, "review-plan", &x.Plan)
	if returning {
		x.Baseline = "verified"
		x.Revision = x.Plan.BaselineDigest
	} else {
		var inventory, resolution map[string]any
		var bundle struct{ Pin map[string]any }
		fixture(t, "inventory", &inventory)
		fixture(t, "unresolved", &resolution)
		fixture(t, "onboarding", &bundle)
		b, err := json.Marshal(map[string]any{"inventory": inventory, "resolution": resolution, "pin": bundle.Pin})
		if err != nil {
			t.Fatal(err)
		}
		x.Plan.InputsDigest = fmt.Sprintf("%x", sha256.Sum256(b))
		x.Plan.Outcome = "needs_decision"
		web := &x.Plan.Decisions[1]
		web.Configured, web.Effective, web.Reason = nil, nil, "conflict"
	}
	state, _ = review.Reduce(state, review.Result{Request: request, Snapshot: x})
	s := Open(state)
	if s.view.PlanDigest == "" {
		t.Fatal(state.View())
	}
	return s
}

func navigate(t *testing.T, s Screen, key string) Screen {
	t.Helper()
	next, c := s.Key(key, false)
	if c != (Choice{}) {
		t.Fatalf("navigation submitted a choice on %q", key)
	}
	return next
}

func checkText(t *testing.T, text string, width int) {
	t.Helper()
	for _, line := range strings.Split(text, "\n") {
		if len(line) > width || strings.IndexFunc(line, func(r rune) bool { return r < 32 || r > 126 }) >= 0 {
			t.Fatalf("unsafe or wide line %q", line)
		}
	}
}

func golden(t *testing.T, name, text string) {
	t.Helper()
	data, err := os.ReadFile("testdata/" + name + ".golden")
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != text {
		t.Fatalf("unexpected %s transcript\n%s", name, text)
	}
}

func TestTerminal(t *testing.T) {
	p := screen(t, false)
	t.Run("SF-27-11", func(t *testing.T) {
		text := p.Render(120, false)
		checkText(t, text, 120)
		golden(t, "wide", text)
		if !strings.Contains(text, " | Components (4)") {
			t.Fatal(text)
		}
		for _, path := range []string{"Api.csproj", "Manifest go.mod", "tools/go.mod", "web/package.json"} {
			if !strings.Contains(text, path) {
				t.Fatal(path)
			}
		}
	})
	t.Run("SF-27-12", func(t *testing.T) {
		s := navigate(t, p, "Down")
		before := s.Render(120, false)
		focus, digest := s.view.Focus, s.view.PlanDigest
		text := s.Render(60, false)
		golden(t, "stacked", text)
		if strings.Contains(text, " | ") || !strings.Contains(text, "> 2. pnpm") || strings.Index(text, "Components") < strings.Index(text, "Decide later") {
			t.Fatal(text)
		}
		_, c := s.Key("Enter", false)
		if c.Component != focus || c.Manager != "pnpm" || c.PlanDigest != digest || s.Render(120, false) != before {
			t.Fatal(c)
		}
	})
	t.Run("SF-27-13", func(t *testing.T) {
		text := p.Render(32, false)
		checkText(t, text, 32)
		golden(t, "linear", text)
		long := scope()
		long.Bindings[0].Root = "/demo/" + strings.Repeat("abc", 31)
		out := Open(selected(long)).Render(32, false)
		checkText(t, out, 32)
		if !strings.Contains(strings.ReplaceAll(out, "\n", ""), long.Bindings[0].Root) {
			t.Fatal(out)
		}
		for _, key := range []string{"1", "2", "3"} {
			_, a := p.Key(key, false)
			_, b := p.Key(key, false)
			if a != b || a.Component != p.view.Focus || a.Defer != (key == "3") {
				t.Fatal(a)
			}
		}
	})
	t.Run("SF-27-14", func(t *testing.T) {
		text := p.Render(80, false)
		checkText(t, text, 80)
		for _, word := range []string{"Local preview   ready", "Deployment      blocked"} {
			if !strings.Contains(text, word) {
				t.Fatal(text)
			}
		}
	})
	t.Run("SF-27-15", func(t *testing.T) {
		state := selected(scope())
		state, _ = review.Reduce(state, review.Confirm{Prompt: state.View().Prompt, Inspect: true})
		s := Open(state)
		if s.Render(80, false) != "~/ Forge   demo\nInspection\nWaiting for inspection results.\n? Help\n" || s.Render(80, false) != s.Render(80, true) {
			t.Fatal(s.Render(80, false))
		}
	})
	t.Run("SF-27-16", func(t *testing.T) {
		s := navigate(t, p, "Tab")
		overlay := navigate(t, s, "?")
		if !strings.Contains(overlay.Render(60, false), "Esc   Return") {
			t.Fatal("missing help")
		}
		overlay = navigate(t, overlay, "Enter")
		if navigate(t, overlay, "Esc").Render(60, false) != s.Render(60, false) {
			t.Fatal("lost focus")
		}
	})
	t.Run("SF-27-17", func(t *testing.T) {
		s := screen(t, true)
		revision := s.view.Revision
		for i, want := range []string{"Pending decisions", "Components (4)", "Effective  pnpm", "Deployment      blocked", "Current verified revision"} {
			text := s.Render(92, true)
			if !strings.Contains(text, revision) || !strings.Contains(text, want) || !strings.Contains(text, fmt.Sprintf("> %d.", i+1)) {
				t.Fatal(text)
			}
			s = navigate(t, s, "Tab")
		}
		if s.page != 0 || navigate(t, s, "Left").page != 4 || navigate(t, s, "3").page != 2 {
			t.Fatal("dashboard navigation")
		}
	})
	t.Run("SF-27-18", func(t *testing.T) {
		s := screen(t, false)
		s.view.Components[0].Path = "name\x1b]8;;file:///tmp/link\x07\x1b[2J\r\n\u202e\xff"
		text := s.Render(90, true)
		checkText(t, text, 90)
		if !strings.Contains(text, "\\x1b") || !strings.Contains(text, "\\u202e") {
			t.Fatal(text)
		}
	})
	t.Run("SF-27-19", func(t *testing.T) {
		t.Setenv("NO_COLOR", "1")
		t.Setenv("TERM", "dumb")
		dir := t.TempDir()
		if err := os.Mkdir(dir+"/.tforge", 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dir+"/.tforge/nidavellir.yaml", []byte("color.accent: HOSTILE"), 0600); err != nil {
			t.Fatal(err)
		}
		t.Chdir(dir)
		if got := p.Render(120, false); strings.Contains(got, "HOSTILE") || !strings.HasPrefix(got, "~/ Forge") {
			t.Fatal(got)
		}
	})
	t.Run("SF-27-20", func(t *testing.T) {
		s := Open(selected(scope()))
		text := s.Render(120, true)
		golden(t, "scope", text)
		for _, part := range []string{"Scope", "Selected roots", "demo/api = /demo/api", "demo/app = /demo/app", "Inspection requires consent.", "Writing needs separate approval.", "> 1. No"} {
			_, rest, ok := strings.Cut(text, part)
			if !ok || strings.Contains(rest, part) {
				t.Fatal(part)
			}
			text = rest
		}
	})
}

func TestBreakpoints(t *testing.T) {
	s := screen(t, false)
	for _, width := range []int{1, 31, 32, 59, 60, 99, 100, 120, 512} {
		text := s.Render(width, false)
		checkText(t, text, width)
		if strings.Contains(text, " | ") != (width >= 100) {
			t.Fatal(width, text)
		}
		if width >= 32 && strings.Contains(text, "Enter a number") != (width < 60) {
			t.Fatal(width, text)
		}
		if strings.Contains(s.Render(width, true), " | ") {
			t.Fatal("linear mode used columns")
		}
	}
}

func TestInspectionAnswers(t *testing.T) {
	sc := scope()
	sc.Bindings[0].Root = "/demo/space here "
	s := Open(selected(sc))
	if !strings.Contains(s.Render(120, true), "/demo/space\\x20here\\x20") {
		t.Fatal("ambiguous path", s.Render(120, true))
	}
	_, decline := s.Key("Enter", false)
	if decline.Prompt == nil || decline.Inspect {
		t.Fatal("inspection must default to No")
	}
	s = navigate(t, s, "Right")
	_, accept := s.Key("Enter", false)
	if !accept.Inspect || accept.Prompt != decline.Prompt {
		t.Fatal("wrong prompt")
	}
	for _, key := range []string{"Enter", "2"} {
		if _, c := s.Key(key, true); c != (Choice{}) {
			t.Fatal("repeated consent")
		}
	}
	sc.Bindings[0].Root = "/demo/" + strings.Repeat("x", maxLabel)
	s = Open(selected(sc))
	if !strings.Contains(s.Render(120, true), "Inspection unavailable") {
		t.Fatal("unmarked clipping")
	}
	navigate(t, s, "2")
	navigate(t, s, "Enter")
}

func TestEscapedScope(t *testing.T) {
	sc := scope()
	sc.Bindings[0].Root = "/demo/\u754c\u0301\x1b[2J\n"
	s := Open(selected(sc))
	text := s.Render(32, true)
	checkText(t, text, 32)
	if !strings.Contains(strings.ReplaceAll(text, "\n", ""), "/demo/\\u754c\\u0301\\x1b[2J\\n") {
		t.Fatal(text)
	}
	for _, key := range []string{"0", "+1", "03", "-1", "999", "Esc", "D", "E"} {
		navigate(t, s, key)
	}
}
