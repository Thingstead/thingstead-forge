package goreader

import (
	"strings"
	"testing"
)

const example = "module demo.test/a\r\ngo 1.26.12 // module hidden\ntoolchain go1.26.13\nrequire (\n demo.test/b/v2 v2.0.0 // indirect\n)\nreplace demo.test/b => ../../b\n"

func TestModule(t *testing.T) {
	if got, ok := Parse(example); !ok || got != (Facts{"1.26.12", "go1.26.13", true}) {
		t.Fatal(got, ok)
	}
	for _, bad := range []string{"module shadow", "go 1.26.12", "toolchain go1.27.1", "require (", "require (\nmodule other\n)", "require dep latest",
		"require demo.test/lib/v2 v1.2.3", "require demo.test/lib v2.2.3", "require demo.test/lib/v1 v1.2.3",
		"replace dep => ../broken\"", "replace x => ../b)", "replace secret => https://bad", "retract v1.2.3", "/* hidden */", "\xff", strings.Repeat(" ", 4097), strings.Repeat("require x v1.2.3\n", 4096), strings.Repeat("\n", 1<<20)} {
		if got, ok := Parse(example + bad); ok || got != (Facts{}) {
			t.Errorf("accepted or leaked partial facts for %d byte suffix", len(bad))
		}
	}
	for _, bad := range []string{"", "// module fake", "module ../x", "module \"example.test/a\"", "module x\ngo nonsense", "module x\ntoolchain go", "module x\ntoolchain other", "module x\ngo 01.2"} {
		if _, ok := Parse(bad); ok {
			t.Errorf("accepted %q", bad)
		}
	}
}

func FuzzModule(f *testing.F) {
	for _, s := range []string{example, "module x\nrequire (\n", "module x\n// module y", "module x\x00", "module x\nreplace x => ../../outside"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		got, ok := Parse(s)
		if !ok && got != (Facts{}) {
			t.Fatal("partial facts")
		}
		if ok {
			if _, again := Parse(s + "\nmodule duplicate\n"); again {
				t.Fatal("duplicate module accepted")
			}
		}
	})
}

func BenchmarkModule(b *testing.B) {
	data := example + strings.Repeat("require demo.test/b v1.0.0\n", 1000)
	b.ReportAllocs()
	for b.Loop() {
		if _, ok := Parse(data); !ok {
			b.Fatal("synthetic module rejected")
		}
	}
}

func TestModuleLocalReplacements(t *testing.T) {
	const first = "replace example.org/x => ../one\n"
	const second = "replace example.org/x => ../two\n"
	const other = "replace example.org/y => ../two\n"
	for _, tc := range []struct {
		name, lines string
		valid       bool
	}{
		{"conflict", first + second, false},
		{"nonadjacent reverse conflict", second + other + first, false},
		{"distinct literals", first + "replace example.org/x => .././one\n", false},
		{"identical", first + first, true},
		{"distinct sources", first + other, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := Parse("module example.org/app\n" + tc.lines)
			if ok != tc.valid || got != (Facts{IgnoredReplace: tc.valid}) {
				t.Fatalf("facts=%+v valid=%v", got, ok)
			}
		})
	}
}
