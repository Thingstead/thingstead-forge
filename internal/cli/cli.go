// Package cli adapts offline queries to command-line streams.
package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/Thingstead/thingstead-forge/internal/explain"
	"github.com/Thingstead/thingstead-forge/internal/transport/mcp"
)

const usage = "Usage: thingstead-forge explain SUBJECT --repo ID=PATH --repo ID=PATH --source OWNER/REPO [--format text|json]"

const serveUsage = "Usage: thingstead-forge mcp serve SUBJECT --repo ID=PATH --repo ID=PATH --source OWNER/REPO"

func Run(args []string, out, diag io.Writer) int {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Fprintln(out, usage)
		fmt.Fprintln(out, discoverUsage)
		fmt.Fprintln(out, serveUsage)
		fmt.Fprintln(out, recallUsage)
		fmt.Fprintln(out, initUsage)
		return 0
	}
	if len(args) > 0 && args[0] == "init" {
		return runInit(args[1:], out, diag)
	}
	if len(args) > 0 && args[0] == "recall" {
		return runRecall(args[1:], out, diag)
	}
	if len(args) > 0 && args[0] == "discover" {
		return runDiscover(args[1:], out, diag)
	}
	serving := len(args) > 0 && args[0] == "mcp"
	help, command := usage, "explain"
	if serving {
		help, command = serveUsage, "serve"
		args = args[1:]
	}
	for _, arg := range args {
		if arg == "--help" || arg == "-h" {
			fmt.Fprintln(out, help)
			return 0
		}
	}
	if len(args) < 2 || args[0] != command {
		fmt.Fprintln(diag, help)
		return 2
	}
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	roots := make(map[string]string)
	flags.Func("repo", "ID=PATH", func(binding string) error {
		name, path, ok := strings.Cut(binding, "=")
		if !ok || path == "" || roots[name] != "" {
			return explain.ErrInvalidQuery
		}
		roots[name] = path
		return nil
	})
	var source, format string
	flags.Func("source", "OWNER/REPO", once(&source))
	if !serving {
		flags.Func("format", "text or json", once(&format))
	}
	if err := flags.Parse(args[2:]); err != nil || flags.NArg() != 0 || (serving && args[len(args)-1] == "--") || (format != "" && format != "text" && format != "json") {
		fmt.Fprintln(diag, help)
		return 2
	}
	scope, err := explain.Bind(args[1], source, roots)
	var result explain.Result
	if err == nil {
		defer scope.Close()
		if serving {
			if err := mcp.Serve(context.Background(), scope, os.Stdin, out); err != nil {
				fmt.Fprintln(diag, "Cannot serve the explanation.")
				return 3
			}
			return 0
		}
		result, err = scope.Query(args[1])
	}
	if errors.Is(err, explain.ErrInvalidQuery) {
		fmt.Fprintln(diag, help)
		return 2
	}
	if err != nil {
		fmt.Fprintln(diag, "Cannot safely read the selected repositories or formula.")
		return 3
	}
	if format == "json" {
		err = json.NewEncoder(out).Encode(result)
	} else {
		_, err = io.WriteString(out, render(result))
	}
	if err != nil {
		fmt.Fprintln(diag, "Cannot write the explanation.")
		return 3
	}
	return 0
}

func once(dst *string) func(string) error {
	return func(s string) error {
		if *dst != "" || s == "" {
			return explain.ErrInvalidQuery
		}
		*dst = s
		return nil
	}
}

func render(r explain.Result) string {
	var text strings.Builder
	if len(r.Relationships) == 0 {
		fmt.Fprintf(&text, "%s / %s: %s\n", r.Tap, r.Subject, r.Observation)
	} else {
		edge := r.Relationships[0]
		e := edge.Evidence[0]
		fmt.Fprintf(&text, "%s distributes %s\nSource  %s/%s:%d\n", edge.From, edge.To, e.Repository, e.Path, e.Line)
		fmt.Fprintf(&text, "Release %s %s %s\nSHA256 %s\n", e.Source, e.Tag, e.Archive, e.SHA256)
	}
	fmt.Fprintf(&text, "Reference %s\nInstallation %s\nPublication %s\n", r.Verification.Reference, r.Verification.Installation, r.Verification.Publication)
	return text.String()
}
