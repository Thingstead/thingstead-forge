package cli

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/Thingstead/thingstead-forge/internal/conventions"
	"github.com/Thingstead/thingstead-forge/internal/discovery"
	"github.com/Thingstead/thingstead-forge/internal/workspace"
)

const discoverUsage = "Usage: thingstead-forge discover --repo ID=PATH [--repo ID=PATH ...] [--profile FILE] [--format text|json]"

func runDiscover(args []string, out, diag io.Writer) int {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Fprintln(out, discoverUsage)
		return 0
	}
	flags := flag.NewFlagSet("discover", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	var bindings []string
	var profile, format string
	flags.Func("repo", "ID=PATH", func(s string) error { bindings = append(bindings, s); return nil })
	flags.Func("profile", "FILE", once(&profile))
	flags.Func("format", "text or json", once(&format))
	if err := flags.Parse(args); err != nil || flags.NArg() != 0 || (format != "" && format != "json" && format != "text") {
		fmt.Fprintln(diag, discoverUsage)
		return 2
	}
	result, err := discovery.Query(bindings, profile)
	switch {
	case errors.Is(err, workspace.ErrInvalidBinding):
		fmt.Fprintln(diag, discoverUsage)
		return 2
	case errors.Is(err, conventions.ErrProfile), errors.Is(err, workspace.ErrProfileSize):
		fmt.Fprintln(diag, "Invalid discovery profile.")
		return 2
	case err != nil:
		fmt.Fprintln(diag, "Cannot safely read the selected repositories or profile.")
		return 3
	}
	if format == "json" {
		err = json.NewEncoder(out).Encode(result)
	} else {
		_, err = io.WriteString(out, renderDiscovery(result))
	}
	if err != nil {
		fmt.Fprintln(diag, "Cannot write discovery result.")
		return 3
	}
	if !result.Complete {
		return 4
	}
	return 0
}

func renderDiscovery(result discovery.Result) string {
	var text strings.Builder
	if !result.Complete {
		fmt.Fprintln(&text, "Discovery incomplete")
	}
	for _, repo := range result.Repositories {
		status := "complete"
		if !repo.Complete {
			status = "incomplete"
		}
		fmt.Fprintf(&text, "%s (%s)\n", repo.ID, status)
		for _, d := range repo.Diagnostics {
			fmt.Fprintf(&text, "  diagnostic %s %q\n", d.Code, d.Path)
		}
		for _, m := range repo.Markers {
			fmt.Fprintf(&text, "  marker %s %q\n", m.Kind, m.Path)
		}
		for _, c := range repo.Components {
			fmt.Fprintf(&text, "  %s %q\n", c.Stack, c.Manifest)
			renderPractice(&text, "manager", c.Manager)
			renderPractice(&text, "tests", c.Tests)
			for _, e := range c.Evidence {
				fmt.Fprintf(&text, "    evidence %s %q", e.Kind, e.Path)
				if e.Manager != "" {
					fmt.Fprintf(&text, " manager=%s", e.Manager)
				}
				if e.SHA256 != "" {
					fmt.Fprintf(&text, " sha256=%s", e.SHA256)
				}
				text.WriteByte('\n')
			}
		}
	}
	return text.String()
}

func renderPractice(text *strings.Builder, name string, p conventions.Practice) {
	fmt.Fprintf(text, "    %s observed=%v effective=%v resolution=%s conflict=%t\n", name, p.Observed, p.Effective, p.Resolution, p.Conflict)
	for _, rule := range p.Configured {
		fmt.Fprintf(text, "      configured %s %v %s#%s\n", rule.Role, rule.Values, rule.ProfileSHA256, rule.Pointer)
	}
}
