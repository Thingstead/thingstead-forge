package conventions

import (
	"slices"
	"strings"
	"testing"
)

func TestStrictProfile(t *testing.T) {
	const valid = `{"apiVersion":"factory/v1alpha1","kind":"Profile","metadata":{"name":"p"},"spec":{"practices":[]}}`
	for _, raw := range []string{"", valid + valid, valid + strings.Repeat(" ", 1<<20), strings.Replace(valid, "name", "Name", 1),
		strings.Replace(valid, `"name"`, `"name":"first","na\u006de"`, 1),
		strings.Replace(valid, `"practices":[]`, `"practices":null`, 1),
		strings.Replace(valid, `"practices"`, `"extends":"builtin/default","practices"`, 1),
		strings.Replace(valid, `"practices"`, `"unknown":"hidden","practices"`, 1),
		strings.Replace(valid, `"practices"`, `"miseTasks":[{"component":"web","check":"test","task":"verify","run":"x"}],"practices"`, 1),
	} {
		if _, err := ParseProfile([]byte(raw)); err != ErrProfile {
			t.Fatalf("bad input accepted, length %d", len(raw))
		}
	}
	if _, err := ParseProfile([]byte(valid + strings.Repeat(" ", 1<<20-len(valid)))); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"../web", "/web", "web/../api", "foo/*", "web/", "C:/web", "web\\api", "**"} {
		if validDirectory(p) {
			t.Errorf("accepted directory %q", p)
		}
	}
}

func TestIntersectionAndSpecificity(t *testing.T) {
	f := Facts{Stack: "node", Directory: "web", Tests: []string{"vitest", "jest"}}
	wildcard := practice{"node", "**", "npm", []string{"npm", "pnpm"}, []string{"jest", "vitest"}}
	exact := practice{"node", "web", "pnpm", []string{"pnpm"}, []string{"vitest", "jest"}}
	for _, rules := range [][]practice{{wildcard, exact}, {exact, wildcard}} {
		p := Profile{practices: rules}
		manager, tests := p.Resolve(f)
		if manager.Resolution != "default" || !slices.Equal(manager.Effective, []string{"pnpm"}) || !slices.Equal(tests.Effective, []string{"jest", "vitest"}) || tests.Conflict {
			t.Fatal(manager, tests)
		}
	}
	exact.managers = []string{"yarn"}
	exact.tests = []string{"mocha"}
	m, tests := Profile{practices: []practice{exact, wildcard}}.Resolve(f)
	if m.Resolution != "blocked" || tests.Resolution != "blocked" || len(m.Effective)+len(tests.Effective) != 0 {
		t.Fatal(m, tests)
	}
}

func TestSelections(t *testing.T) {
	f := Facts{Stack: "node", Repository: "demo/app", Directory: ".", Managers: []string{"npm"}, DeclaredManager: "npm"}
	m, _ := Profile{}.Resolve(f)
	if m.Resolution != "declared" {
		t.Fatal(m)
	}
	p := Profile{practices: []practice{{"node", "**", "pnpm", []string{"pnpm", "npm"}, []string{"jest", "vitest"}}}}
	f.Managers = nil
	f.DeclaredManager = ""
	f.UnsupportedManager = true
	m, _ = p.Resolve(f)
	if m.Resolution != "unsupported" || len(m.Effective) != 0 {
		t.Fatal(m)
	}
	p.overrides = []override{{"demo/app", ".", "npm", []string{"vitest", "jest"}}}
	f.Shared = true
	m, tests := p.Resolve(f)
	if m.Resolution != "ambiguous" || tests.Resolution != "ambiguous" {
		t.Fatal(m, tests)
	}
	f.Shared = false
	m, tests = p.Resolve(f)
	if m.Resolution != "override" || tests.Resolution != "override" || !slices.Equal(tests.Effective, []string{"jest", "vitest"}) {
		t.Fatal(m, tests)
	}
}

func TestProfileCase(t *testing.T) {
	const profile = `{"apiVersion":"factory/v1alpha1","kind":"Profile","metadata":{"name":"Example"},"spec":{"practices":[{"stack":"node","path":"Web","defaultManager":"npm","allowedManagers":["npm"],"testFrameworks":["jest"]}]}}`
	for _, name := range []string{"node", "npm", "jest"} {
		if _, err := ParseProfile([]byte(strings.Replace(profile, name, strings.ToUpper(name), 1))); err != ErrProfile {
			t.Fatal("accepted noncanonical rule", name)
		}
	}
	p, err := ParseProfile([]byte(profile))
	if err != nil {
		t.Fatal(err)
	}
	m, _ := p.Resolve(Facts{Directory: "web", Stack: "node"})
	if m.Resolution != "unknown" {
		t.Fatal("directory case ignored")
	}
}
