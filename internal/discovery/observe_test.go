package discovery

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/Thingstead/thingstead-forge/internal/workspace"
)

func fixtures(t *testing.T) map[string]workspace.Inventory {
	t.Helper()
	raw, err := os.ReadFile("../../docs/bootstrap/sf-05/cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		ID    string
		Files map[string]string
	}
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	inputs := map[string]workspace.Inventory{}
	for _, c := range cases {
		root := workspace.Inventory{ID: "demo/app"}
		for p, s := range c.Files {
			root.Files = append(root.Files, workspace.File{Path: p, Data: []byte(s)})
		}
		inputs[c.ID] = root
	}
	return inputs
}

func one(t *testing.T, input workspace.Inventory) Repository {
	t.Helper()
	got, err := Observe([]workspace.Inventory{input})
	if err != nil || len(got) != 1 || got[0].ID != input.ID {
		t.Fatalf("inventory: %#v, %v", got, err)
	}
	return got[0]
}

func TestFixtures(t *testing.T) {
	cases := fixtures(t)
	for id, want := range map[string][]string{
		"B01": {"web/package.json node npm "},
		"B02": {"web/package.json node pnpm "},
		"B03": {"admin/package.json node pnpm ", "web/package.json node npm "},
		"B06": {"web/package.json node pnpm "},
		"B09": {"package.json node bun jest,vitest"},
		"C01": {"web/package.json node npm,pnpm "},
		"C05": {"web/package.json node npm,yarn "},
		"B04": {"api/Api.csproj dotnet nuget xunit", "web/package.json node npm "},
		"B05": {"tests/A.csproj dotnet nuget nunit", "tests/B.fsproj dotnet nuget mstest"},
	} {
		t.Run(id, func(t *testing.T) {
			r := one(t, cases[id])
			switch id {
			case "B06":
				if !slices.Equal(r.Markers, []Marker{{"mise.toml", "environment"}}) {
					t.Fatal(r.Markers)
				}
			case "B09":
				if !slices.Equal(r.Components[0].Evidence[:2], []Evidence{{Path: "bun.lock", Kind: "lock", Manager: "bun"}, {Path: "bun.lockb", Kind: "lock", Manager: "bun"}}) {
					t.Fatal("both lock paths must survive")
				}
			case "C05":
				if r.Components[0].DeclaredManager != "yarn" {
					t.Fatal("missing explicit selection")
				}
			}
			var facts []string
			for _, c := range r.Components {
				facts = append(facts, strings.Join([]string{c.Manifest, c.Stack, strings.Join(c.Managers, ","), strings.Join(c.Tests, ",")}, " "))
			}
			if !r.Complete || len(r.Diagnostics) != 0 || !slices.Equal(facts, want) {
				t.Fatalf("facts %q, want %q, diagnostics %v", facts, want, r.Diagnostics)
			}
		})
	}
}

func TestInvalidManifests(t *testing.T) {
	cases := fixtures(t)
	for id, input := range map[string]workspace.Inventory{"B07": cases["B07"], "B08": cases["B08"]} {
		t.Run(id, func(t *testing.T) {
			bad := input.Files[0].Path
			input.Files = append(input.Files, workspace.File{Path: "a/package.json", Data: []byte("{}")})
			r := one(t, input)
			if r.Complete || len(r.Components) != 0 || !slices.Equal(r.Diagnostics, []workspace.Diagnostic{{Path: bad, Code: "invalid-manifest"}}) {
				t.Fatalf("partial or unsanitized result: %+v", r)
			}
		})
	}
	for name, invalid := range map[string][]string{
		"package.json": {`[]`, `null`, `{}{}`, `{"packageManager":"npm","packageManager":"yarn"}`, `{"dependencies":{"jest":false}}`, "{\"x\":\"\xff\"}"},
		"api.csproj":   {`<NotProject/>`, `<Project/><Project/>`, `<Project>`, `<?xml version="1.0"?><?xml version="1.0"?><Project/>`, `<Project>&custom;</Project>`, `<Project a="1" a="2"/>`},
	} {
		for _, data := range invalid {
			r := one(t, manifest(name, data))
			if r.Complete || len(r.Components) != 0 || len(r.Diagnostics) != 1 || r.Diagnostics[0].Code != "invalid-manifest" {
				t.Fatalf("accepted %q", data)
			}
		}
	}
}

func manifest(name, data string) workspace.Inventory {
	return workspace.Inventory{ID: "demo/app", Files: []workspace.File{{Path: name, Data: []byte(data)}}}
}

func TestPassiveDeclarations(t *testing.T) {
	for _, input := range []workspace.Inventory{
		manifest("package.json", `{"packageManager":"${secret}","scripts":{"test":"jest"}}`),
		manifest("package.json", `{"packageManager":"other@1"}`),
		manifest("App.csproj", `<Project><ItemGroup Condition="false"><PackageReference Include="NUnit"/></ItemGroup></Project>`),
		manifest("App.csproj", `<Project><ItemGroup><PackageReference Include="Xunit" Condition="false"/></ItemGroup></Project>`),
		manifest("App.csproj", `<Project><ItemGroup><PackageReference Include="$(Package)"/></ItemGroup></Project>`),
		manifest("App.csproj", `<Project><Target><ItemGroup><PackageReference Include="xunit"/></ItemGroup></Target></Project>`),
	} {
		r := one(t, input)
		if !r.Complete || len(r.Components) != 1 || len(r.Diagnostics) != 1 || r.Diagnostics[0].Code != "unsupported-declaration" {
			t.Fatalf("missing unsupported declaration: %+v", r)
		}
		c := r.Components[0]
		if !c.UnsupportedManager || len(c.Managers)+len(c.Tests) != 0 || c.DeclaredManager != "" {
			t.Fatal(c)
		}
	}
}

func TestEvidenceAndOrdering(t *testing.T) {
	input := manifest("nested/package.json", `{"packageManager":"NPM","dependencies":{"Jest":"1"},"devDependencies":{"jest":"2"}}`)
	for _, name := range []string{"yarn.lock", "nested/package-lock.json", "a/.mise.toml", "b/.tool-versions", ".node-version", ".nvmrc", "global.json", "X.sln", "Directory.Packages.props"} {
		input.Files = append(input.Files, workspace.File{Path: name, Data: []byte("SF05_CANARY")})
	}
	got := one(t, input)
	c := got.Components[0]
	if !slices.Equal(c.Managers, []string{"npm"}) || !slices.Equal(c.Tests, []string{"jest"}) || len(got.Markers) != 7 || !slices.Equal(got.Diagnostics, []workspace.Diagnostic{{Path: "yarn.lock", Code: "orphan-lock"}}) {
		t.Fatal(got)
	}
	if len(c.Evidence) != 2 || c.Evidence[0].SHA256 != "" || c.Evidence[1].SHA256 != fmt.Sprintf("%x", sha256.Sum256(input.Files[0].Data)) {
		t.Fatal(c.Evidence)
	}
	raw, _ := json.Marshal(got)
	if strings.Contains(string(raw), "SF05_CANARY") {
		t.Fatal("leaked marker")
	}
	slices.Reverse(input.Files)
	if !reflect.DeepEqual(got, one(t, input)) {
		t.Fatal("changed result after reordering")
	}
	i := len(input.Files) - 1
	input.Files[i].Data = append(input.Files[i].Data, '\n')
	if one(t, input).Components[0].Evidence[1].SHA256 == c.Evidence[1].SHA256 {
		t.Fatal("digest unchanged")
	}
}

func TestBoundaries(t *testing.T) {
	good := manifest("web/package.json", "{}")
	bad := workspace.Inventory{ID: "bad", Limit: &workspace.Diagnostic{Path: ".", Code: "entry-limit"}}
	result, err := Observe([]workspace.Inventory{good, bad})
	if err != nil || len(result) != 2 || result[0].ID != "bad" || result[0].Complete || !result[1].Complete || result[0].Diagnostics[0] != *bad.Limit {
		t.Fatal(result, err)
	}
	for _, p := range []string{"../root", "/secret", "a/../b", "u\\n", "C:/private", "x\n", string([]byte{255})} {
		if r, err := Observe([]workspace.Inventory{manifest(p, "{}")}); err == nil || r != nil {
			t.Fatal("unsafe path returned")
		}
	}
}

func TestScanToObservation(t *testing.T) {
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		t.Skip("unsupported workspace platform")
	}
	tmp := t.TempDir()
	root := filepath.Join(tmp, "repo")
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	check(os.MkdirAll(filepath.Join(root, ".git", "hooks"), 0700))
	t.Setenv("PATH", tmp)
	marker := filepath.Join(tmp, "invoked")
	t.Setenv("SF05_MARKER", marker)
	for _, name := range []string{"npm", "node", "git", "mise", "dotnet", "repo/.git/hooks/post-checkout"} {
		check(os.WriteFile(filepath.Join(tmp, name), []byte("#!/bin/sh\n: > \"$SF05_MARKER\"\n"), 0700))
	}
	for name, data := range map[string]string{
		"package.json": `{"scripts":{"install":"node"}}`,
		"mise.toml":    `[tasks.install]`,
		"Demo.csproj":  `<Project><Import Project="outside.props"/><Target Name="X"><Exec Command="dotnet"/></Target></Project>`,
	} {
		check(os.WriteFile(filepath.Join(root, name), []byte(data), 0600))
	}
	inventories, err := workspace.Scan([]string{"repo=" + root}, workspace.DefaultLimits())
	check(err)
	r := one(t, inventories[0])
	if !r.Complete || len(r.Components) != 2 || len(r.Markers) != 1 {
		t.Fatal(r)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatal("unexpected execution")
	}
}
