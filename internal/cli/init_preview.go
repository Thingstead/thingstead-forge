package cli

import (
	"context"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Thingstead/thingstead-forge/internal/onboarding"
	"github.com/Thingstead/thingstead-forge/internal/review"
	"github.com/Thingstead/thingstead-forge/internal/workspace"
)

// parseInitPreview prepares explicit SF-20 inputs without opening any path.
// The host must supply terminal state separately before calling runReview.
func parseInitPreview(cwd string, args []string) (reviewInput, int) {
	if !filepath.IsAbs(cwd) || filepath.Clean(cwd) != cwd || len(args)%2 != 0 {
		return reviewInput{}, 2
	}
	var in reviewInput
	resolve := func(name string) string {
		// Never let Join clean away a link or missing directory before Havn sees it.
		if name == "" || strings.Contains("/"+name+"/", "/../") {
			return ""
		}
		if filepath.IsAbs(name) {
			return filepath.Clean(name)
		}
		return filepath.Join(cwd, name)
	}
	for len(args) > 0 {
		flag, value := args[0], args[1]
		args = args[2:]
		if value == "" || strings.HasPrefix(value, "--") {
			return reviewInput{}, 2
		}
		switch flag {
		case "--name":
			if in.Scope.Name != "" {
				return reviewInput{}, 2
			}
			in.Scope.Name = value
		case "--workspace":
			if in.Scope.Destination != "" {
				return reviewInput{}, 2
			}
			in.Scope.Destination = resolve(value)
			if in.Scope.Destination == "" {
				return reviewInput{}, 2
			}
		case "--repo":
			id, root, ok := strings.Cut(value, "=")
			if !ok {
				return reviewInput{}, 2
			}
			in.Scope.Bindings = append(in.Scope.Bindings, review.Binding{ID: id, Root: resolve(root)})
		case "--format":
			if in.Format != "" || (value != "text" && value != "json") {
				return reviewInput{}, 2
			}
			in.Format = value
		default:
			return reviewInput{}, 2
		}
	}
	if in.Format == "" {
		in.Format = "text"
	}
	session, _ := review.Reduce(review.Start(), review.Select{Scope: in.Scope})
	view := session.View()
	if view.Phase == "stopped" {
		return reviewInput{}, view.Exit
	}
	in.Scope = view.Scope
	return in, 0
}

func bindInit(scope review.Scope) (*workspace.OnboardingScope, error) {
	bindings := make([]string, len(scope.Bindings))
	for i, b := range scope.Bindings {
		bindings[i] = b.ID + "=" + b.Root
	}
	return workspace.BindOnboarding(scope.Destination, bindings)
}

// runInitPreview is the private composition root. The host supplies fresh
// offline resources on each observation. It cannot supply a plan or a writer.
func runInitPreview(ctx context.Context, in reviewInput, h reviewHost, resources func() onboarding.Resources) (out reviewOutput) {
	var roots *workspace.OnboardingScope
	var choices []onboarding.ManagerSelection
	// Only known evaluation ticks advance this session's high-water mark.
	// Ravn treats unknown time as unverified, never a reset.
	var lastTick int64
	var haveTick bool
	defer func() {
		if roots != nil && roots.Close() != nil {
			out = refused(3)
		}
	}()
	h.previewOnly = true
	h.offer = nil
	h.observe = func(ctx context.Context, s review.Scope, selected selection) projection {
		incomplete := projection{snapshot: review.Snapshot{Safe: true}}
		if ctx.Err() != nil {
			return incomplete
		}
		if roots == nil {
			var err error
			roots, err = bindInit(s)
			if err != nil {
				return projection{}
			}
		}
		if resources == nil {
			return incomplete
		}
		r := resources()
		if ctx.Err() != nil {
			return incomplete
		}
		if r.Proofs.TimeKnown {
			if haveTick && r.Proofs.Now < lastTick {
				return projection{stale: true}
			}
			lastTick, haveTick = r.Proofs.Now, true
		}
		if selected != (selection{}) {
			choices = slices.DeleteFunc(choices, func(c onboarding.ManagerSelection) bool { return c.Component == selected.Component })
			choices = append(choices, onboarding.ManagerSelection{Component: selected.Component, Manager: selected.Manager})
		}
		x, pin, err := onboarding.FreshPreview(roots, s.Name, r, choices)
		if err == workspace.ErrInvalidBinding {
			return projection{}
		}
		if err != nil {
			return incomplete
		}
		return projection{snapshot: x, pins: localPins{Resources: pin}}
	}
	return runReview(ctx, in, h)
}
