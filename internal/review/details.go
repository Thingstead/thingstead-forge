package review

import (
	"crypto/sha256"
	"fmt"
	"path"
	"reflect"
	"regexp"
	"slices"
)

// Document is local-only. Cleared requires the coordinator to have verified
// schema, secret exclusion and safe disclosure of BOTH versions. Owned
// means verified existing ownership for updates or intended ownership for creates.
type Document struct {
	Path           string
	Before, After  string `json:"-"`
	Owned, Cleared bool
}

type Diff struct {
	Document
	Action, Reason string
}

type Source struct{ Component, Manager, Path string }
type Suggestion struct{ Source, Target string }

// Details are deliberately outside the portable plan and its digest.
type Details struct {
	Sources           []Source
	Suggestions       []Suggestion
	DeploymentExpired bool
	Files             []Document
}

var sourcePath = regexp.MustCompile("^[A-Za-z0-9_-][A-Za-z0-9._-]*(/[A-Za-z0-9_-][A-Za-z0-9._-]*)*$")

func validText(text string, pin *string) bool {
	if pin == nil || len(text) == 0 || len(text) > 1<<20 {
		return false
	}
	for i := 0; i < len(text); i++ {
		b := text[i]
		if b != '\n' && (b < 32 || b > 126) {
			return false
		}
	}
	return fmt.Sprintf("%x", sha256.Sum256([]byte(text))) == *pin
}

// Validate all rows before exposing any bytes. Exact review uses only the
// printable ASCII and LF subset supported by the terminal fallback.
func diffs(plan Plan, files []Document) ([]Diff, bool) {
	reasons := map[string]string{".tforge/workspace.yaml": "workspace", ".tforge/catalog.yaml": "catalog", ".tforge/profiles/engineering.yaml": "practices"}
	if len(files) != len(plan.Changes) || len(files) > len(reasons) {
		return nil, false
	}
	var result []Diff
	for i, f := range files {
		c := plan.Changes[i]
		if !f.Owned || !f.Cleared || c.Path != f.Path || reasons[c.Path] == "" || reasons[c.Path] != c.Reason || !validText(f.After, c.After) {
			return nil, false
		}
		if i > 0 && files[i-1].Path >= f.Path {
			return nil, false
		}
		switch c.Action {
		case "create":
			if f.Before != "" || c.Before != nil {
				return nil, false
			}
		case "update":
			if !validText(f.Before, c.Before) || f.Before == f.After {
				return nil, false
			}
		default:
			return nil, false
		}
		result = append(result, Diff{f, c.Action, c.Reason})
	}
	return result, true
}

func (s Session) details(x Snapshot, owners map[string]string) Session {
	d := x.Details
	if d == nil {
		return s
	}
	v := &s.view
	// Every observed manager must remain attributable to its own component.
	dirs := make(map[string]string, len(v.Components))
	for _, c := range v.Components {
		dirs[c.ID()] = path.Dir(c.Path)
	}
	type observation struct{ component, manager string }
	missing := map[observation]bool{}
	for _, m := range v.Managers {
		for _, name := range m.Observed {
			missing[observation{m.ComponentDigest, name}] = true
		}
	}
	for _, src := range d.Sources {
		if len(src.Path) > 4096 || !sourcePath.MatchString(src.Path) || owners[src.Component] == "" {
			return stop(3)
		}
		key := observation{src.Component, src.Manager}
		if _, ok := missing[key]; !ok || dirs[src.Component] != path.Dir(src.Path) {
			return stop(4)
		}
		missing[key] = false
	}
	for _, absent := range missing {
		if absent {
			return stop(4)
		}
	}
	for _, link := range d.Suggestions {
		if owners[link.Source] == "" || owners[link.Target] == "" || link.Source == link.Target {
			return stop(4)
		}
	}
	if d.DeploymentExpired && v.Readiness.Deployment != "blocked" {
		return stop(4)
	}
	v.Sources = slices.Clone(d.Sources)
	v.Suggestions = slices.Clone(d.Suggestions)
	v.DeploymentExpired = d.DeploymentExpired
	if len(v.Questions) > 0 {
		if len(d.Files) != 0 {
			return stop(3)
		}
		return s
	}
	rows, ok := diffs(x.Plan, d.Files)
	if !ok {
		return stop(3)
	}
	if (len(rows) > 0) != (x.Plan.Outcome == "planned") {
		return stop(4)
	}
	// Pin validated non-practice changes by value, including their before
	// and after hashes. A resolved plan with none still pins the empty set.
	// A restricted retry above has no preview and keeps the last pin.
	var fixed []Change
	for _, c := range x.Plan.Changes {
		if c.Reason != "practices" {
			fixed = append(fixed, c)
		}
	}
	pin := digest(fixed)
	if s.fixedChanges != "" && s.fixedChanges != pin {
		return stop(4)
	}
	s.fixedChanges = pin
	v.Diffs = rows
	if v.Phase == "practices" {
		v.Phase = "review"
		v.Focus = "changes"
	}
	return s
}

// Generation is local to this particular projection, even after re-binding
// the same portable inputs at different physical roots.
type Generation struct{ marker byte }
type Answer struct {
	Generation                     *Generation
	PlanDigest, Component, Manager string
	Defer                          bool
}

type Replan struct{ answer Answer }

func (r Replan) Answer() Answer { return r.answer }

// Choose consumes the current answer once. The host must use the returned
// session while it rebuilds the full snapshot from trusted inputs.
func (s Session) Choose(a Answer) (Session, Replan) {
	v := s.view
	if v.Phase != "practices" || v.Generation == nil || a.Generation != v.Generation || a.PlanDigest != v.PlanDigest || a.Component != v.Focus {
		return s, Replan{}
	}
	i := slices.IndexFunc(v.Managers, func(m Decision) bool { return m.ComponentDigest == a.Component })
	if i < 0 {
		return s, Replan{}
	}
	if a.Defer {
		if a.Manager != "" || v.Managers[i].Effective != nil {
			return s, Replan{}
		}
		s.view.Exit = 5
		s.view.Reason = "needs_decision"
		s.view.Generation = &Generation{}
		return s, Replan{}
	}
	if !slices.Contains(v.Managers[i].Observed, a.Manager) {
		return s, Replan{}
	}
	req := Replan{a}
	s.prior = &v
	s.replan = req
	s.view = View{Phase: "replanning", Scope: v.Scope, Layout: v.Layout}
	return s, req
}

type Replanned struct {
	Request  Replan
	Snapshot Snapshot
}

func (Replanned) sessionEvent() {}

func (s Session) finish(e Replanned) Session {
	if s.prior == nil || s.replan != e.Request {
		return s
	}
	old := s.prior
	next := Session{view: s.view, fixedChanges: s.fixedChanges}.receive(e.Snapshot)
	v := next.view
	if v.Phase == "stopped" || v.Phase == "scope" {
		return next
	}
	if e.Snapshot.Details == nil || v.Phase == "overview" || !slices.Equal(old.Components, v.Components) || !slices.Equal(old.Sources, v.Sources) || len(old.Managers) != len(v.Managers) {
		return stop(4)
	}
	a := e.Request.answer
	for i, m := range v.Managers {
		prev := old.Managers[i]
		if prev.ComponentDigest != a.Component {
			if !reflect.DeepEqual(prev, m) {
				return stop(4)
			}
			continue
		}
		if m.ComponentDigest != a.Component || !slices.Equal(prev.Observed, m.Observed) {
			return stop(4)
		}
		if m.Effective == nil {
			if m.Reason != "restricted" || m.Configured != nil {
				return stop(4)
			}
		} else if *m.Effective != a.Manager || m.Configured == nil || *m.Configured != a.Manager || m.Reason != "override" {
			return stop(4)
		}
	}
	return next
}

// Edit returns to the selected practice without restoring a prior diff.
type Edit struct {
	Component  string
	Generation *Generation
}

func (Edit) sessionEvent() {}
func (s Session) edit(e Edit) Session {
	if s.view.Phase != "review" || e.Generation != s.view.Generation {
		return s
	}
	for _, d := range s.view.Managers {
		if d.ComponentDigest == e.Component && len(d.Observed) > 1 {
			s.view.Phase = "practices"
			s.view.Generation = &Generation{}
			s.view.Focus = e.Component
			s.view.Diffs = nil
			return s
		}
	}
	return s
}
