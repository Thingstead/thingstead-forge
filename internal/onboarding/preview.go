package onboarding

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"

	"github.com/Thingstead/thingstead-forge/internal/discovery"
	"github.com/Thingstead/thingstead-forge/internal/engineering"
	"github.com/Thingstead/thingstead-forge/internal/presets"
	"github.com/Thingstead/thingstead-forge/internal/ravn/readiness"
	"github.com/Thingstead/thingstead-forge/internal/review"
	"github.com/Thingstead/thingstead-forge/internal/rune"
	"github.com/Thingstead/thingstead-forge/internal/workspace"
)

// Resources are supplied by trusted composition, never decoded from a checkout.
// The policy pin is independently reviewed. A matching hash alone grants nothing.
type Resources struct {
	builtin      bool
	Bundle       presets.Pin
	PolicyDigest string
	AllowedNode  []string
	Workers      readiness.Inventory
	Routes       []readiness.Proposal
	Proofs       readiness.ProofContext
}

// BuiltinResources supplies the reviewed offline policy. No worker, clock,
// credential, route or proof is configured by this entry point.
func BuiltinResources() Resources {
	return Resources{builtin: true, Bundle: presets.BuiltinPin(),
		AllowedNode:  []string{"bun", "npm", "pnpm", "yarn"},
		PolicyDigest: builtinPolicyDigest}
}

const builtinPolicyDigest = "6401c4ce4353e12f2339fe9a3e52b7d7a0aa1d1ff4a8fae863bf6a276e04632d"

func hashBytes(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }

func (r Resources) practices(inv Inventory) (rune.ReviewInput, error) {
	allowed := slices.Clone(r.AllowedNode)
	if len(allowed) == 0 || !slices.IsSorted(allowed) || len(slices.Compact(slices.Clone(allowed))) != len(allowed) {
		return rune.ReviewInput{}, rune.ErrPin
	}
	for _, v := range allowed {
		switch v {
		case "npm", "pnpm", "yarn", "bun":
		default:
			return rune.ReviewInput{}, rune.ErrPin
		}
	}
	document := map[string]any{"allowed": allowed}
	if r.builtin {
		if r.PolicyDigest != builtinPolicyDigest {
			return rune.ReviewInput{}, rune.ErrPin
		}
		document["version"] = "1"
	}
	raw, err := json.Marshal(document)
	if err != nil || hashBytes(raw) != r.PolicyDigest {
		return rune.ReviewInput{}, rune.ErrPin
	}
	ref := r.PolicyDigest + "#/allowed"
	policy := engineering.Policy{Digest: r.PolicyDigest, Rules: map[string][]string{ref: allowed}, Components: map[engineering.Key]engineering.ComponentPolicy{}}
	for _, c := range inv.Components {
		key := engineering.Key{Repository: c.Repository, Stack: c.Stack, Manifest: c.Manifest}
		rule := engineering.ComponentPolicy{ComponentDigest: c.ID}
		if c.Stack == "node" {
			rule.Managers = engineering.Requirements{Required: true, Restrictions: []rune.Restriction{{Source: ref, Allowed: allowed}}}
		}
		policy.Components[key] = rule
	}
	return engineering.PracticeInput(inv.Practices, policy)
}

var workspaceName = regexp.MustCompile("^[a-z][a-z0-9-]{0,62}$")

// FreshPreview builds only a create-only proposal. The caller holds the
// confirmed scope for the session. The second result pins pre-choice evidence
// across replans without incorporating proof refreshes or local handles.
func FreshPreview(scope *workspace.OnboardingScope, name string, r Resources, choices []ManagerSelection) (review.Snapshot, string, error) {
	var empty review.Snapshot
	if !workspaceName.MatchString(name) || !scope.FreshDestination() {
		return empty, "", workspace.ErrInvalidBinding
	}
	bundle, err := presets.Compose(r.Bundle, presets.Selection{NewUnconfigured: true})
	if err != nil {
		return empty, "", err
	}
	inv, err := Inspect(scope, workspace.DefaultLimits())
	if err != nil && err != ErrIncompleteInventory {
		return empty, "", workspace.ErrInvalidBinding
	}
	if err != nil {
		return empty, "", err
	}
	input, err := r.practices(inv)
	if err != nil {
		return empty, "", err
	}
	base, err := rune.Review(input)
	if err != nil {
		return empty, "", err
	}
	result := base
	for _, choice := range choices {
		if err := applyChoice(&input, base, choice); err != nil {
			return empty, "", err
		}
	}
	if len(choices) > 0 {
		result, err = rune.Review(input)
		if err != nil {
			return empty, "", err
		}
	}
	report, err := r.evaluate(name)
	if err != nil {
		return empty, "", err
	}
	snapshot, ok := inv.Mixed.Snapshot()
	if !ok {
		return empty, "", ErrIncompleteInventory
	}
	raw, err := json.Marshal(snapshot)
	var portable map[string]any
	if err != nil || json.Unmarshal(raw, &portable) != nil {
		return empty, "", ErrIncompleteInventory
	}
	pin := map[string]string{"version": bundle.Pin.Version, "digest": bundle.Pin.Digest}
	inputs, err := PracticeDigest(portable, pin, result)
	if err != nil {
		return empty, "", err
	}
	original := inputs
	if len(choices) > 0 {
		original, err = PracticeDigest(portable, pin, base)
	}
	if err != nil {
		return empty, "", err
	}
	// Local comparisons also cover reader evidence omitted from the wire
	// inventory. Go workspace files carry hashes, sums only their presence.
	var groups [][]discovery.Source
	for _, root := range inv.Mixed.Roots {
		groups = append(groups, root.Go.Workspaces, root.Go.Sums)
	}
	local, err := json.Marshal(struct {
		Practices string
		Markers   []discovery.Source
	}{original, discovery.MergeSources(groups...)})
	if err != nil {
		return empty, "", err
	}
	layout := "independent"
	if scope.ParentDestination() {
		layout = "parent"
	}
	plan := review.Plan{APIVersion: "factory/v1alpha1", Kind: "AdoptionPlan", Workspace: name, Layout: layout, Repositories: scope.IDs(),
		InputsDigest: inputs, PolicyDigest: result.PolicyDigest, BaselineDigest: hashBytes([]byte(`["absent","absent","absent"]`)),
		Changes: []review.Change{}, Decisions: []review.Decision{}, Outcome: "needs_decision",
		Readiness: review.Readiness{Local: string(report.Summary.Local), Deployment: string(report.Summary.Deployment)}}
	details := &review.Details{}
	for _, finding := range report.Findings {
		if finding.Workload == readiness.Deploy && slices.Contains(finding.Reasons, readiness.Expired) {
			details.DeploymentExpired = true
			break
		}
	}
	var components []review.Component
	for _, t := range result.Traces {
		components = append(components, review.Component{Repository: t.Repository, Stack: t.Stack, Path: t.Manifest})
		for _, m := range t.Manager.Observed {
			for _, source := range m.Sources {
				details.Sources = append(details.Sources, review.Source{Component: t.ComponentDigest, Manager: m.Value, Path: source})
			}
		}
	}
	for _, m := range result.Managers {
		plan.Decisions = append(plan.Decisions, review.Decision{Repository: m.Repository, ComponentDigest: m.ComponentDigest, Configured: m.Configured, Effective: m.Effective, Observed: m.Observed, Reason: m.Reason})
	}
	if result.Exit == 0 {
		plan.Outcome = "planned"
		if err := documents(&plan, details, inv.Components, bundle); err != nil {
			return empty, "", err
		}
	}
	if !scope.FreshDestination() {
		return empty, "", workspace.ErrInvalidBinding
	}
	return review.Snapshot{Safe: true, Complete: true, Baseline: "fresh", Components: components, Plan: plan, Details: details}, hashBytes(local), nil
}

func (r Resources) evaluate(name string) (readiness.Report, error) {
	if r.builtin {
		// Missing proposals in a configured resource set are still an error.
		if len(r.Routes) != 0 || len(r.Workers.Workers) != 0 || len(r.Workers.Providers) != 0 || len(r.Proofs.Observations) != 0 {
			return readiness.Report{}, readiness.ErrProposal
		}
		return readiness.Evaluate(name, r.Workers, nil, r.Proofs)
	}
	local, deploy := false, false
	for _, p := range r.Routes {
		w := p.Workload
		if w.Name == readiness.Preview {
			if w.Route.Placement != readiness.Local || !slices.Contains(w.Required, readiness.Read) {
				return readiness.Report{}, readiness.ErrProposal
			}
			local = true
		}
		if w.Name == readiness.Deploy {
			deploy = true
		}
	}
	if !local || !deploy {
		return readiness.Report{}, readiness.ErrProposal
	}
	return readiness.Evaluate(name, r.Workers, r.Routes, r.Proofs)
}
