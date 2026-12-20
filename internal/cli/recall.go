package cli

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/Thingstead/thingstead-forge/internal/knowledge"
	"github.com/Thingstead/thingstead-forge/internal/recovery"
)

const recallUsage = "Usage: thingstead-forge recall ID --knowledge PATH [--repo ID=PATH --repo ID=PATH --source OWNER/REPO] [--format text|json]"

func runRecall(args []string, out, diag io.Writer) int {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Fprintln(out, recallUsage)
		return 0
	}
	flags := flag.NewFlagSet("recall", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	var root, source, format string
	var bindings []string
	flags.Func("knowledge", "PATH", once(&root))
	flags.Func("source", "OWNER/REPO", once(&source))
	flags.Func("format", "text or json", once(&format))
	flags.Func("repo", "ID=PATH", func(s string) error { bindings = append(bindings, s); return nil })
	// FlagSet consumes a following flag as a string value. A path beginning
	// with a dash must be supplied inline, for example --knowledge=-archive.
	if len(args) == 0 || flags.Parse(args[1:]) != nil || flags.NArg() != 0 ||
		args[len(args)-1] == "--" || root == "" ||
		(strings.HasPrefix(root, "-") && !slices.Contains(args, "--knowledge="+root) && !slices.Contains(args, "-knowledge="+root)) ||
		(format != "" && format != "text" && format != "json") {
		fmt.Fprintln(diag, recallUsage)
		return 2
	}
	r, err := recovery.Query(root, args[0], source, bindings)
	switch {
	case errors.Is(err, knowledge.ErrUsage):
		fmt.Fprintln(diag, recallUsage)
		return 2
	case errors.Is(err, knowledge.ErrInvalid):
		fmt.Fprintln(diag, knowledge.ErrInvalid)
		return 2
	case err != nil:
		fmt.Fprintln(diag, knowledge.ErrUnsafe)
		return 3
	}
	if format == "json" {
		err = json.NewEncoder(out).Encode(r)
	} else {
		_, err = io.WriteString(out, renderRecall(r))
	}
	if err != nil {
		fmt.Fprintln(diag, "Cannot write the recovery result.")
		return 3
	}
	return 0
}

func renderRecall(r recovery.Result) string {
	var b strings.Builder
	m, s := r.Decision.Metadata, r.Decision.Spec
	fmt.Fprintf(&b, "%s · %s\nDecision: %s (recorded)\nRationale:\n", m.Name, m.Title, s.Status)
	for line := range strings.SplitSeq(strings.TrimSuffix(r.Rationale, "\n"), "\n") {
		fmt.Fprintf(&b, "| %s\n", line)
	}
	e := s.Evidence[0]
	fmt.Fprintf(&b, "Recorded: %s/%s:%d %s %s %s %s\n", e.Location.Repository, e.Location.Path, e.Location.Line, e.Source, e.Observation.Tag, e.Observation.Archive, e.Digest.Value)
	if r.Current == nil {
		b.WriteString("Current: unavailable\n")
	} else {
		fmt.Fprintf(&b, "Current: %s", r.Current.Observation)
		if len(r.Current.Relationships) > 0 {
			now := r.Current.Relationships[0].Evidence[0]
			fmt.Fprintf(&b, " %s/%s:%d %s %s %s %s", now.Repository, now.Path, now.Line, now.Source, now.Tag, now.Archive, now.SHA256)
		}
		b.WriteByte('\n')
	}
	v := r.Verification
	fmt.Fprintf(&b, "Evidence: %s (%s)\nDigest: %s\nReference: %s\n", v.Status, v.Reason, v.Digest, v.Reference)
	fmt.Fprintf(&b, "Installation: %s\nPublication: %s\nGrants restored: none\n", v.Installation, v.Publication)
	return b.String()
}
