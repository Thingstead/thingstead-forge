package review

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
)

type Component struct{ Repository, Stack, Path string }

func digest(value any) string {
	data, err := json.Marshal(value)
	if err != nil {
		panic(err)
	} // Only concrete JSON value types below.
	return fmt.Sprintf("%x", sha256.Sum256(data))
}

func (c Component) ID() string { return digest([3]string{c.Repository, c.Stack, c.Path}) }

// These are trusted planner values, never decoded from external plans.
// Keep fields in SF-20 canonical key order for the portable digest.
type Change struct {
	Action string  `json:"action"`
	After  *string `json:"after"`
	Before *string `json:"before"`
	Path   string  `json:"path"`
	Reason string  `json:"reason"`
}

type Decision struct {
	ComponentDigest string   `json:"componentDigest"`
	Configured      *string  `json:"configured"`
	Effective       *string  `json:"effective"`
	Observed        []string `json:"observed"`
	Reason          string   `json:"reason"`
	Repository      string   `json:"repository"`
}

func cloneDecisions(values []Decision) []Decision {
	result := slices.Clone(values)
	for i, d := range result {
		result[i].Observed = slices.Clone(d.Observed)
		if d.Configured != nil {
			v := *d.Configured
			result[i].Configured = &v
		}
		if d.Effective != nil {
			v := *d.Effective
			result[i].Effective = &v
		}
	}
	return result
}

type Readiness struct {
	Deployment string `json:"deployment"`
	Local      string `json:"local"`
}

type Plan struct {
	APIVersion     string     `json:"apiVersion"`
	BaselineDigest string     `json:"baselineDigest"`
	Changes        []Change   `json:"changes"`
	Decisions      []Decision `json:"decisions"`
	InputsDigest   string     `json:"inputsDigest"`
	Kind           string     `json:"kind"`
	Layout         string     `json:"layout"`
	Outcome        string     `json:"outcome"`
	PolicyDigest   string     `json:"policyDigest"`
	Readiness      Readiness  `json:"readiness"`
	Repositories   []string   `json:"repositories"`
	Workspace      string     `json:"workspace"`
}

// Snapshot is assembled only by the trusted coordinator after checking
// physical bindings, required observations, pins and SF-20 plan semantics.
type Snapshot struct {
	Details        *Details
	Safe, Complete bool
	Baseline       string // fresh, verified or missing
	Revision       string
	Components     []Component
	Plan           Plan
}

var pin = regexp.MustCompile("^[0-9a-f]{64}$")

func readyState(value string) bool {
	return value == "ready" || value == "blocked" || value == "unknown"
}

func (s Session) receive(x Snapshot) Session {
	if !x.Safe {
		return stop(3)
	}
	if !x.Complete {
		return stop(4)
	}
	if x.Baseline == "missing" {
		s.view.Phase = "scope"
		s.view.Focus = "bindings"
		s.view.Reason = "missing_baseline"
		return s
	}
	p := x.Plan
	if p.Workspace != s.view.Scope.Name || p.Layout != s.view.Layout || len(p.Repositories) != len(s.view.Scope.Bindings) {
		return stop(3)
	}
	for i, b := range s.view.Scope.Bindings {
		if p.Repositories[i] != b.ID {
			return stop(3)
		}
	}
	if p.APIVersion != "factory/v1alpha1" || p.Kind != "AdoptionPlan" ||
		!pin.MatchString(p.InputsDigest) || !pin.MatchString(p.PolicyDigest) || !pin.MatchString(p.BaselineDigest) ||
		!readyState(p.Readiness.Local) || !readyState(p.Readiness.Deployment) {
		return stop(4)
	}

	owners := map[string]string{}
	for _, c := range x.Components {
		if !slices.Contains(p.Repositories, c.Repository) {
			return stop(3)
		}
		id := c.ID()
		if c.Stack == "" || c.Path == "" || owners[id] != "" {
			return stop(4)
		}
		owners[id] = c.Repository
	}
	seen := map[string]bool{}
	for _, d := range p.Decisions {
		if d.Repository == "" || owners[d.ComponentDigest] != d.Repository || seen[d.ComponentDigest] {
			return stop(4)
		}
		seen[d.ComponentDigest] = true
		if d.Effective == nil {
			s.view.Questions = append(s.view.Questions, d.ComponentDigest)
		}
	}
	if len(s.view.Questions) > 0 {
		if p.Outcome != "needs_decision" {
			return stop(4)
		}
	} else if p.Outcome != "planned" && p.Outcome != "unchanged" {
		return stop(4)
	}
	switch x.Baseline {
	case "fresh":
		s.view.Phase = "practices"
		s.view.Focus = "components"
		if len(s.view.Questions) > 0 {
			s.view.Focus = s.view.Questions[0]
		}
	case "verified":
		if !pin.MatchString(x.Revision) {
			return stop(4)
		}
		s.view.Phase = "overview"
		s.view.Focus = "readiness"
		s.view.Revision = x.Revision
	default:
		return stop(4)
	}
	s.view.Managers = cloneDecisions(p.Decisions)
	s.view.Components = slices.Clone(x.Components)
	s.view.PlanDigest = digest(p)
	s.view.Readiness = p.Readiness
	s.view.Generation = &Generation{}
	return s.details(x, owners)
}
