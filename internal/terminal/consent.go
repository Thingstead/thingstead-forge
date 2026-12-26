package terminal

import (
	"fmt"
	"strings"

	"github.com/Thingstead/thingstead-forge/internal/review"
)

// Guided adds the final review step only for a host that can present
// complete frames. The ordinary Open screen remains preview-only.
func Guided(session review.Session) Screen {
	s := Open(session)
	v := s.view
	s.guided = true
	if v.Phase == "review" && len(v.Diffs) > 0 && v.Readiness.Local == "ready" && displayable(v.Scope) {
		s.canPrompt = true
		for _, c := range v.Components {
			if !identifiable(c) {
				s.canPrompt = false
			}
		}
	}
	return s
}

// Preview adds a separate finish event with no write intent.
func Preview(session review.Session) Screen {
	s := Open(session)
	s.guided, s.previewOnly = true, true
	s.canPrompt = s.view.Phase == "review" && len(s.view.Diffs) > 0 && displayable(s.view.Scope)
	for _, c := range s.view.Components {
		if !identifiable(c) {
			s.canPrompt = false
		}
	}
	return s
}

func (s Screen) approval(linear bool) []string {
	if s.previewOnly {
		return append([]string{"Finish preview?", "No files will be written."}, menu(s.options, s.cursor, linear)...)
	}
	v := s.view
	created := 0
	for _, d := range v.Diffs {
		if d.Action == "create" {
			created++
		}
	}
	lines := []string{"Write workspace configuration?", "Destination " + localPath(v.Scope.Destination), "Layout " + v.Layout,
		fmt.Sprintf("Create %d   Update %d   Remove 0", created, len(v.Diffs)-created),
		"Repositories remain unchanged"}
	for _, b := range v.Scope.Bindings {
		lines = append(lines, label(b.ID)+" = "+localPath(b.Root))
	}
	lines = append(lines, s.readiness()...)
	return append(lines, menu(s.options, s.cursor, linear)...)
}

// Pending shows only the operation in progress. A reviewed session here
// means the host is checking the confirmed projection before handoff.
func Pending(session review.Session, columns int) string {
	v := session.View()
	message := "Waiting for inspection results."
	switch v.Phase {
	case "replanning":
		message = "Refreshing review"
	case "review":
		message = "Rechecking before write"
	}
	lines := []string{"~/ Forge   " + label(v.Scope.Name), message, "Esc or Ctrl+C   Cancel"}
	return strings.Join(wrap(lines, min(max(columns, 1), 512)), "\n") + "\n"
}

// PreviewPending is a refresh without an approval or write path.
func PreviewPending(session review.Session, columns int) string {
	lines := []string{"~/ Forge   " + label(session.View().Scope.Name), "Refreshing preview", "Esc or Ctrl+C   Cancel"}
	return strings.Join(wrap(lines, min(max(columns, 1), 512)), "\n") + "\n"
}
