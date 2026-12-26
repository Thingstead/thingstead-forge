package terminal

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Thingstead/thingstead-forge/internal/review"
)

// Make spaces in local paths visible even at line boundaries.
func localPath(p string) string { return strings.ReplaceAll(label(p), " ", "\\x20") }

func identifiable(c review.Component) bool {
	for _, field := range []string{c.Repository, c.Path, c.Stack} {
		if field == "" || len(field) > maxLabel {
			return false
		}
	}
	return true
}

func identity(c review.Component) []string {
	return []string{"Repository " + label(c.Repository), "Manifest " + localPath(c.Path), "Stack " + label(c.Stack)}
}

func menu(items []string, current int, linear bool) []string {
	lines := make([]string, len(items))
	for i, item := range items {
		mark := "  "
		if i == current {
			mark = "> "
		}
		lines[i] = mark + strconv.Itoa(i+1) + ". " + label(item)
		if linear && i == current {
			lines[i] += " (Focused)"
		}
	}
	return lines
}

func (s Screen) content(linear bool, width int) (left, right, footer []string) {
	v := s.view
	if s.help {
		left = []string{"Help"}
		if v.Phase == "overview" {
			left = append(left, "1-5   Open a dashboard section", "Tab or arrows   Change section")
		} else if len(s.options) > 0 {
			left = append(left, "Tab or arrows   Move focus", "Number or Enter   Answer")
		}
		if s.panel == "" {
			left = append(left, s.shortcuts()...)
		}
		return left, nil, []string{"Esc   Return"}
	}
	if s.approving {
		return s.approval(linear), nil, []string{"Tab or arrows move focus", "Number or Enter selects   Esc cancels"}
	}
	if s.guided && s.panel == "D" {
		footer = []string{"D   Return   Esc   Cancel"}
		if s.previewOnly && s.canPrompt {
			footer = append(footer, "A   Finish preview   No files will be written.")
		} else if s.previewOnly {
			footer = append(footer, "Preview exceeds display limits.")
		} else if s.canPrompt {
			footer = append(footer, "A   Continue to write confirmation")
		} else {
			footer = append(footer, "Write unavailable. Check local readiness and display limits.")
		}
		return s.expanded(width), nil, footer
	}
	if s.panel != "" {
		return s.expanded(width), nil, []string{"Esc   Return"}
	}
	footer = []string{"? Help"}
	if len(s.options) > 0 {
		footer = []string{"Tab or arrows move focus", "Number or Enter selects   ? Help"}
	}
	switch v.Phase {
	case "scope":
		left = []string{"Scope"}
		if len(v.Fields) > 0 {
			left = append(left, "1. Destination", "2. Workspace name", "3. Explicit repository bindings")
		} else {
			left = append(left, "Destination "+localPath(v.Scope.Destination), "Layout "+label(v.Layout), "Selected roots")
			for _, b := range v.Scope.Bindings {
				left = append(left, label(b.ID)+" = "+localPath(b.Root))
			}
		}
		left = append(left, "Inspection requires consent.", "Writing needs separate approval.")
		switch {
		case v.Reason == "missing_baseline":
			left = append(left, "Protected baseline missing. Review bindings.")
		case !displayable(v.Scope):
			left = append(left, "Inspection unavailable. Scope exceeds display limit.")
		case len(s.options) > 0:
			left = append(left, "Inspect these roots?")
			left = append(left, menu(s.options, s.cursor, linear)...)
		}
	case "inspecting":
		left = []string{"Inspection", "Waiting for inspection results."}
	case "replanning":
		left = []string{"Refreshing review"}
	case "review":
		left = []string{"Review", fmt.Sprintf("%d file changes", len(v.Diffs))}
		for _, d := range v.Diffs {
			left = append(left, d.Action+" "+d.Path)
		}
		for i, line := range menu(s.options, s.cursor, linear) {
			left = append(left, line)
			left = append(left, identity(s.editable[i])...)
		}
		if s.guided {
			left = append(left, s.managers()...)
			left = append(left, "D   Review complete diff   Esc   Cancel")
		}
		right = s.readiness()
	case "practices":
		left = []string{"Practices"}
		if len(s.options) > 0 {
			left = append(left, identity(s.focused)...)
			for _, m := range v.Managers {
				if m.ComponentDigest == v.Focus && m.Reason == "restricted" {
					left = append(left, "Restricted by policy. Effective manager unset.")
				}
			}
			left = append(left, "Which manager should Forge use?")
			left = append(left, menu(s.options, s.cursor, linear)...)
			left = append(left, "Existing files stay in place.")
		} else if len(v.Questions) > 0 {
			left = append(left, "Manager choice unavailable.", "Component identity cannot be displayed in full.")
		} else {
			left = append(left, s.managers()...)
		}
		right = append(s.catalog(), s.readiness()...)
	case "overview":
		left = menu(sections[:], s.page, linear)
		footer = []string{"1-5 or Tab or arrows   Navigate", "? Help"}
		switch s.page {
		case 0:
			right = []string{fmt.Sprintf("Pending decisions   %d", len(v.Questions)), fmt.Sprintf("%d components in %d repositories", len(v.Components), len(v.Scope.Bindings))}
			right = append(right, s.readiness()...)
		case 1:
			right = s.catalog()
		case 2:
			right = s.managers()
		case 3:
			for i, line := range menu(s.options, s.cursor, linear) {
				left = append(left, line)
				left = append(left, identity(s.editable[i])...)
			}
			right = s.readiness()
		case 4:
			right = []string{"Current verified revision shown above."}
		}
	case "stopped":
		left = []string{"Session ended", label(v.Reason)}
	default:
		left = []string{"No active review"}
	}
	return left, right, append(footer, s.shortcuts()...)
}

func (s Screen) catalog() []string {
	lines := []string{fmt.Sprintf("Components (%d)", len(s.view.Components))}
	for _, c := range s.view.Components {
		fields := identity(c)
		if c.ID() == s.view.Focus {
			fields[0] = "> " + fields[0]
		}
		lines = append(lines, fields...)
	}
	return lines
}

func (s Screen) readiness() []string {
	lines := []string{"Local preview   " + label(s.view.Readiness.Local), "Deployment      " + label(s.view.Readiness.Deployment)}
	if s.view.DeploymentExpired {
		lines = append(lines, "Deployment proof expired.")
	}
	return lines
}

func value(p *string) string {
	if p == nil {
		return "unset"
	}
	return label(*p)
}

func (s Screen) managers() []string {
	lines := []string{"Manager decisions"}
	names := make(map[string]review.Component, len(s.view.Components))
	for _, c := range s.view.Components {
		names[c.ID()] = c
	}
	for _, m := range s.view.Managers {
		lines = append(lines, identity(names[m.ComponentDigest])...)
		lines = append(lines, "Observed   "+label(strings.Join(m.Observed, ", ")), "Configured "+value(m.Configured), "Effective  "+value(m.Effective), "Reason     "+label(m.Reason))
	}
	return lines
}
