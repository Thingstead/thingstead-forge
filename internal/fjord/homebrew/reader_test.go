package homebrew

import (
	"strings"
	"testing"
)

func TestReference(t *testing.T) {
	for _, tc := range []struct{ host, want string }{
		{"github.com", "matched"},
		{"example.invalid", "unrelated"},
	} {
		t.Run(tc.host, func(t *testing.T) {
			data := "class Tool < Formula\n  url 'https://" + tc.host + "/Example/tool/releases/download/v2/tool.zip'\nend\n"
			if got := Inspect([]byte(data), "Example/tool"); got.Observation != tc.want {
				t.Fatalf("got %q, want %q", got.Observation, tc.want)
			}
		})
	}
}

func TestSyntax(t *testing.T) {
	input := "# Header\r\nclass Tool < Formula\r\n\turl 'https://GITHUB.com/Example/tool/releases/download/v2/tool.zip'\r\nend\r\n"
	got := Inspect([]byte(input), "example/Tool")
	if got.Observation != "matched" || got.Line != 3 || got.Tag != "v2" || got.Archive != "tool.zip" {
		t.Fatal(got)
	}
	for _, s := range []string{"gitHub.com:443", "github.com#", "github.com?", "github.com/../..", "github.com\\", "github.com:", "github.com\xff"} {
		if result := Inspect([]byte(strings.Replace(input, "GITHUB.com", s, 1)), "Example/tool"); result.Observation != "unsupported" {
			t.Errorf("%q: %+v", s, result)
		}
	}
}
