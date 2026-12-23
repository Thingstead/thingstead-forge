package misereader

import (
	"fmt"
	"strings"
	"testing"
)

func TestLiteralRejectsInvalidFile(t *testing.T) {
	for _, suffix := range []string{
		"go='25'", "[tools]", "[tools.go]", "node='24' junk", "node=\"\"\"\n[tools]\n\"\"\"", "node=['24',,]", "node=[['24']]", "node=\"escaped\\t\"", "node='unfinished", "node = '24' # \x00", "node = '24' # \xff", "node='24'\r", "#" + strings.Repeat("a", 4096), strings.Repeat("#\n", 1<<19),
	} {
		got, ok := Parse("[tools]\ngo='1.26'\n" + suffix)
		if ok || len(got.Hints)+len(got.Diagnostics) != 0 {
			t.Fatal("invalid input retained facts")
		}
	}
}

func TestLiteralQuotesAndLimits(t *testing.T) {
	f, ok := Parse("# header\r\n[tools] # test\r\ngo = '1.26'\r\nnode=true\n[tasks.test]\nrun=\"# [tools] go='9'\"")
	if !ok || len(f.Hints) != 1 || f.Hints[0] != (Hint{"go", "1.26"}) || len(f.Diagnostics) != 2 {
		t.Fatal(f)
	}
	var b strings.Builder
	for i := range 4096 {
		fmt.Fprintf(&b, "k%d=false\n", i)
	}
	if _, ok := Parse(b.String()); !ok {
		t.Fatal("boundary rejected")
	}
	if _, ok := Parse(b.String() + "extra=true"); ok {
		t.Fatal("too many statements")
	}
}

func FuzzLiteral(f *testing.F) {
	for _, s := range []string{"[tools]\ngo='1.26'", "[tools]\nnode=['24']", "[tools]\ngo='1'\ngo='2'", "[env]\nx=\"\"\"\n[tools]", "\xff"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		got, ok := Parse(s)
		if !ok && len(got.Hints)+len(got.Diagnostics) != 0 {
			t.Fatal("partial facts")
		}
		if len(got.Hints) > 2 {
			t.Fatal("duplicate tool")
		}
		for _, h := range got.Hints {
			if h.Tool != "go" && h.Tool != "node" || !version(h.Value) {
				t.Fatal("nonliteral hint")
			}
		}
	})
}

func BenchmarkLiteral(b *testing.B) {
	var input strings.Builder
	input.WriteString("[tools]\nnode='24'\n")
	for i := range 1000 {
		fmt.Fprintf(&input, "[tasks.task%d]\nrun='ignored'\n", i)
	}
	s := input.String()
	b.ReportAllocs()
	for b.Loop() {
		if _, ok := Parse(s); !ok {
			b.Fatal("fixture")
		}
	}
}
