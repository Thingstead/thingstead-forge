// Package review models guided setup without opening checkouts or granting writes.
package review

import (
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

type Binding struct{ ID, Root string }

// Scope uses absolute slash-separated local paths supplied by the coordinator.
// A lexical match never replaces physical containment checks at open time.
type Scope struct {
	Destination, Name string
	Bindings          []Binding
}

func (s Scope) clone() Scope { s.Bindings = slices.Clone(s.Bindings); return s }

var (
	nameID = regexp.MustCompile("^[a-z][a-z0-9-]{0,62}$")
	repoID = regexp.MustCompile("^[a-z][a-z0-9-]{0,62}(/[a-z][a-z0-9-]{0,62})?$")
)

func validPath(p string) bool {
	return path.IsAbs(p) && path.Clean(p) == p && utf8.ValidString(p) && !strings.ContainsRune(p, 0)
}

func contains(dir, p string) bool {
	return p == dir || strings.HasPrefix(p, strings.TrimSuffix(dir, "/")+"/")
}

// ValidIDs checks the workspace and repository identifiers before path resolution.
func (s Scope) ValidIDs() bool {
	if !nameID.MatchString(s.Name) || len(s.Bindings) == 0 {
		return false
	}
	seen := make(map[string]bool, len(s.Bindings))
	for _, b := range s.Bindings {
		if !repoID.MatchString(b.ID) || seen[b.ID] {
			return false
		}
		seen[b.ID] = true
	}
	return true
}

func (s Scope) layout() (string, int) {
	if !validPath(s.Destination) || !s.ValidIDs() {
		return "", 2
	}
	for _, b := range s.Bindings {
		if !validPath(b.Root) {
			return "", 2
		}
	}
	parent := contains(s.Destination, s.Bindings[0].Root)
	for i, b := range s.Bindings {
		if contains(b.Root, s.Destination) || contains(path.Join(s.Destination, ".tforge"), b.Root) || contains(s.Destination, b.Root) != parent {
			return "", 3
		}
		for _, prior := range s.Bindings[:i] {
			if contains(prior.Root, b.Root) || contains(b.Root, prior.Root) {
				return "", 3
			}
		}
	}
	if parent {
		return "parent", 0
	}
	return "independent", 0
}

// Prompt identifies the exact display of a scope. Even a re-selection
// of identical bindings gets a distinct non-zero-sized token.
type Prompt struct{ marker byte }

type View struct {
	Generation                   *Generation
	Sources                      []Source
	Suggestions                  []Suggestion
	DeploymentExpired            bool
	Diffs                        []Diff
	Prompt                       *Prompt
	Fields                       []string
	Managers                     []Decision
	Phase, Focus, Reason         string
	Exit                         int
	Scope                        Scope
	Layout, PlanDigest, Revision string
	Components                   []Component
	Questions                    []string
	Readiness                    Readiness
}

type Session struct {
	view         View
	pending      Inspection
	prior        *View
	replan       Replan
	fixedChanges string
}

func (s Session) View() View {
	v := s.view
	v.Sources = slices.Clone(v.Sources)
	v.Suggestions = slices.Clone(v.Suggestions)
	v.Diffs = slices.Clone(v.Diffs)
	v.Fields = slices.Clone(v.Fields)
	v.Managers = cloneDecisions(v.Managers)
	v.Scope = v.Scope.clone()
	v.Components = slices.Clone(v.Components)
	v.Questions = slices.Clone(v.Questions)
	return v
}

// Inspection is an opaque value identifying one confirmed request. Its zero
// value means no request. Only the session holds the selected roots.
type Inspection struct{ id *inspectionID }
type inspectionID struct{ marker byte }

func (s Session) matches(request Inspection) bool {
	return request.id != nil && request == s.pending
}

// ScopeFor resolves a request against the latest session immediately before
// dispatch. Stale and foreign requests disclose no bindings.
func (s Session) ScopeFor(request Inspection) (Scope, bool) {
	if !s.matches(request) {
		return Scope{}, false
	}
	return s.view.Scope.clone(), true
}

type Event interface{ sessionEvent() }
type Select struct{ Scope Scope }
type Confirm struct {
	Prompt  *Prompt
	Inspect bool
}
type Result struct {
	Request  Inspection
	Snapshot Snapshot
}

func (Select) sessionEvent()  {}
func (Confirm) sessionEvent() {}
func (Result) sessionEvent()  {}

func Start() Session {
	return Session{view: View{Phase: "scope", Focus: "destination", Fields: []string{"destination", "name", "bindings"}}}
}

func stop(exit int) Session {
	reason := map[int]string{2: "invalid_input", 3: "unsafe_or_unreadable", 4: "incomplete", 130: "cancelled"}[exit]
	return Session{view: View{Phase: "stopped", Exit: exit, Reason: reason}}
}

// Reduce emits at most one inspection request. Scope edits always discard
// outstanding requests and derived views, even when reselecting identical IDs.
func Reduce(s Session, event Event) (Session, Inspection) {
	if s.view.Phase == "stopped" || s.view.Phase == "" {
		return s, Inspection{}
	}
	switch e := event.(type) {
	case Edit:
		return s.edit(e), Inspection{}
	case Replanned:
		return s.finish(e), Inspection{}
	case Select:
		scope := e.Scope.clone()
		slices.SortFunc(scope.Bindings, func(a, b Binding) int { return strings.Compare(a.ID, b.ID) })
		layout, exit := scope.layout()
		if exit != 0 {
			return stop(exit), Inspection{}
		}
		return Session{view: View{Phase: "scope", Focus: "inspect", Prompt: &Prompt{}, Scope: scope, Layout: layout}}, Inspection{}
	case Confirm:
		if s.view.Prompt == nil || s.view.Prompt != e.Prompt {
			return s, Inspection{}
		}
		s.view.Prompt = nil
		if !e.Inspect {
			return stop(130), Inspection{}
		}
		s.pending = Inspection{id: &inspectionID{}}
		s.view.Phase = "inspecting"
		s.view.Focus = "cancel"
		return s, s.pending
	case Result:
		if !s.matches(e.Request) {
			return s, Inspection{}
		}
		s.pending = Inspection{}
		return s.receive(e.Snapshot), Inspection{}
	}
	return s, Inspection{}
}
