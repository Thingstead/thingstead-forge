package engineering

import (
	"crypto/sha256"
	"fmt"
	"reflect"
	"slices"
	"testing"
)

func hash(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }

const app = "demo/app"

func hint(v string) Hint {
	return Hint{app, "mise.toml", hash("[tools]\ngo = \"" + v + "\"\n[tasks.canary]\nrun = \"DO_NOT_EXECUTE\"\n"), "go", v}
}
func baseline() Inventory {
	return Inventory{Complete: true, Components: []Component{
		{Key: Key{"demo/api", "dotnet", "Api.csproj"}, Digest: "05b409dc966b887a059925bd76676402a896652eb29805dbda15dd1409ebbe0c", ManifestManager: "nuget", Tests: []string{"xunit"}},
		{Key: Key{app, "go", "go.mod"}, Digest: "a5851d443d115555eddbd679f8692a62b9413b0817fdb64946ffa8f3acaf18d2", Minimum: "1.26.12"},
		{Key: Key{app, "go", "tools/go.mod"}, Digest: "45c95f7a6fc380b606bd10d40956dbb3f2a8e1ae0c8936e4d10db9ead0cdf97d", Minimum: "1.26.12"},
		{Key: Key{app, "node", "web/package.json"}, Digest: "b054978a69e8641fdaac884018fdc00ad2548d588e92dc37caf205573dbbb063", Locks: []string{"web/pnpm-lock.yaml", "web/package-lock.json"}},
	}, Hints: []Hint{hint("1.26.12")}, Diagnostics: []Diagnostic{{app, "mise.toml", "task-ignored"}}}
}
func extended(jest bool) Inventory {
	in := baseline()
	web := &in.Components[3]
	web.Tests = []string{"vitest"}
	deps := `"vitest":"1.0.0"`
	if jest {
		web.Tests = append(web.Tests, "jest")
		deps += `,"jest":"29.0.0"`
	}
	web.Digest = hash(`{"name":"web","private":true,"devDependencies":{` + deps + "}}\n")
	in.Components = append(in.Components, Component{Key: Key{app, "node", "admin/package.json"}, Digest: hash("{\"name\":\"admin\",\"devDependencies\":{\"jest\":\"29.0.0\"}}\n"), Tests: []string{"jest"}, Locks: []string{"admin/package-lock.json"}})
	return in
}
func check(t *testing.T, in Inventory) Index {
	t.Helper()
	got := Partition(in)
	if !got.Valid || len(got.Components) != len(in.Components) {
		t.Fatalf("invalid projection %+v", got)
	}
	return got
}
func TestSF22A(t *testing.T) {
	t.Run("SF-22-01", func(t *testing.T) {
		in := baseline()
		api := check(t, in).Components[0]
		src := Source{"Api.csproj", in.Components[0].Digest}
		if api.Key != in.Components[0].Key || !slices.Equal(api.Observations, []Observation{{"manager", "nuget", src}, {"test", "xunit", src}}) {
			t.Fatal(api)
		}
	})
	t.Run("SF-22-02", func(t *testing.T) {
		in := baseline()
		got := check(t, in)
		for i, p := range []string{"go.mod", "tools/go.mod"} {
			e := got.Components[i+1]
			if e.Key != (Key{app, "go", p}) || !slices.Equal(e.Observations, []Observation{{"minimum", "1.26.12", Source{p, in.Components[i+1].Digest}}}) {
				t.Fatal(e)
			}
		}
	})
	t.Run("SF-22-03", func(t *testing.T) {
		in := baseline()
		got := check(t, in)
		if !slices.Equal(got.Hints, in.Hints) || len(got.Disagreements) != 0 || got.Hints[0].Digest != "dc4c8e484189e0d64952f25a669f7f65938aecb1606d192848c982ace7de0f45" {
			t.Fatal(got)
		}
	})
	t.Run("SF-22-04", func(t *testing.T) {
		in := baseline()
		before := check(t, in)
		in.Hints[0] = hint("1.25.0")
		got := check(t, in)
		if !reflect.DeepEqual(before.Components, got.Components) || !slices.Equal(got.Disagreements, []Disagreement{{in.Components[1].Key, "minimum", in.Hints[0]}, {in.Components[2].Key, "minimum", in.Hints[0]}}) {
			t.Fatal(got)
		}
	})
	t.Run("SF-22-05", func(t *testing.T) {
		in := baseline()
		if got := check(t, in); !slices.Equal(got.Diagnostics, in.Diagnostics) {
			t.Fatal(got)
		}
	})
	t.Run("SF-22-06", func(t *testing.T) {
		in := extended(true)
		got := check(t, in)
		web := got.Components[4]
		src := Source{"web/package.json", in.Components[3].Digest}
		if web.Key != in.Components[3].Key || !slices.Equal(web.Observations, []Observation{
			{"manager", "npm", Source{Path: "web/package-lock.json"}}, {"manager", "pnpm", Source{Path: "web/pnpm-lock.yaml"}},
			{"test", "jest", src}, {"test", "vitest", src}}) || !reflect.DeepEqual(got.Components[:4], check(t, extended(false)).Components[:4]) {
			t.Fatal(got)
		}
	})
	t.Run("SF-22-07", func(t *testing.T) {
		in := baseline()
		in.Complete = false
		in.Diagnostics = append(in.Diagnostics, Diagnostic{app, "web/package.json", "invalid-manifest"})
		if got := Partition(in); !reflect.DeepEqual(got, Index{Diagnostics: in.Diagnostics}) {
			t.Fatal(got)
		}
	})
	t.Run("SF-22-08", func(t *testing.T) {
		in := extended(false)
		got := check(t, in)
		admin := got.Components[3]
		in.Components = in.Components[:4]
		if admin.Manifest != "admin/package.json" || !slices.Equal(admin.Observations, []Observation{{"manager", "npm", Source{Path: "admin/package-lock.json"}}, {"test", "jest", Source{admin.Manifest, admin.Digest}}}) || !reflect.DeepEqual(slices.Delete(got.Components, 3, 4), check(t, in).Components) {
			t.Fatal(got)
		}
	})
}

func TestScopeAndOwnership(t *testing.T) {
	in := extended(true)
	in.Components[2].Toolchain = "go1.26.12"
	in.Hints[0].Path = "tools/.mise.toml"
	in.Hints[0].Value = "1.25"
	in.Hints[0].Digest = hash("[tools]\ngo='1.25'\n")
	sibling := in.Components[2]
	sibling.Manifest = "toolshed/go.mod"
	in.Components = append(in.Components, sibling)
	sibling.Repository = "demo/other"
	sibling.Manifest = "tools/go.mod"
	in.Components = append(in.Components, sibling)
	got := check(t, in)
	if !slices.Equal(got.Disagreements, []Disagreement{{in.Components[2].Key, "minimum", in.Hints[0]}, {in.Components[2].Key, "toolchain", in.Hints[0]}}) {
		t.Fatal(got)
	}
	want := check(t, in)
	slices.Reverse(in.Components)
	if !reflect.DeepEqual(got, check(t, in)) {
		t.Fatal("order dependence")
	}
	in.Hints[0] = Hint{}
	in.Diagnostics[0] = Diagnostic{}
	for _, c := range in.Components {
		clear(c.Tests)
		clear(c.Locks)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatal("retained caller storage")
	}
}

func TestInvalidInventory(t *testing.T) {
	for i, change := range []func(*Inventory){
		func(in *Inventory) { in.Complete = false },
		func(in *Inventory) { in.Components[3].Locks[0] = "admin/package-lock.json" },
		func(in *Inventory) { in.Components[1].Digest = "" },
		func(in *Inventory) { in.Components = append(in.Components, in.Components[0]) },
		func(in *Inventory) { in.Components[0].Manifest = "../Api.csproj" },
		func(in *Inventory) { in.Hints[0].Path = "/mise.toml" },
		func(in *Inventory) { in.Diagnostics[0].Code = "invalid-manifest" },
	} {
		in := baseline()
		change(&in)
		if got := Partition(in); !reflect.DeepEqual(got, Index{Diagnostics: in.Diagnostics}) {
			t.Fatalf("%d: %+v", i, got)
		}
	}
}
