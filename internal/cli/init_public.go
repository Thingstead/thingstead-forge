package cli

import (
	"context"
	"io"
	"os"

	"github.com/Thingstead/thingstead-forge/internal/onboarding"
)

const initUsage = "Usage: thingstead-forge init --workspace DIR --name ID --repo ID=DIR [--repo ID=DIR ...] [--format text|json]"

func runInit(args []string, out, diag io.Writer) int {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		return writeInit(out, diag, initUsage+"\n", 0)
	}
	in, exit := parseInitArgs(args, initDirectory)
	if exit != 0 {
		io.WriteString(diag, refused(exit).Stderr)
		return exit
	}
	// With two terminals inspection requires a separate confirmation. Until
	// the guided host is connected, only explicit JSON can inspect in that mode.
	if in.Format == "text" && initTerminal(out) && initTerminal(os.Stdin) {
		io.WriteString(diag, refused(4).Stderr)
		return 4
	}
	result := runInitPreview(context.Background(), in, reviewHost{}, onboarding.BuiltinResources)
	if result.Stderr != "" {
		io.WriteString(diag, result.Stderr)
	}
	return writeInit(out, diag, result.Stdout, result.Exit)
}

func writeInit(out, diag io.Writer, output string, exit int) int {
	if output != "" {
		if n, err := io.WriteString(out, output); err != nil || n != len(output) {
			io.WriteString(diag, refused(3).Stderr)
			return 3
		}
	}
	return exit
}
