package reconciliation

import (
	"cmp"
	"fmt"
	"path"
	"slices"
)

const (
	policyUnavailable reason = "required-policy-unavailable"
	policyChanged     reason = "policy-changed"
	practiceDenied    reason = "practice-ineligible"
	forbiddenChoice   reason = "manager-forbidden"
	readinessDenied   reason = "deployment-ineligible"
	bundleUnavailable reason = "bundle-pin-unavailable"
	bundleChanged     reason = "bundle-changed"
	rebindRequired    reason = "fresh-binding-consent"
	invalidMapping    reason = "invalid-mapping"
	unresolved        reason = "unresolved-endpoint"
)

// These are trusted coordinator projections, never preferences read from
// workspace YAML. Rune supplies permissions for the current policy and
// Ravn supplies a fresh workload verdict. Neither supplies reusable grants.
type policyView struct {
	Digest                                  string
	OrganizationRequired, OrganizationBound bool
	PracticesEligible                       bool
	Allowed                                 map[key][]string
}
type deploymentView struct {
	Policy   string
	Eligible bool
	Revoked  bool
}
type bundlePin struct{ Version, Digest string }
type localBundle struct {
	Pin           bundlePin
	Retrospective string
}
type mapping struct{ From, To string }
type contextView struct {
	Policy     policyView
	Deployment *deploymentView // nil for local review
	Accepted   bundlePin
	Requested  *bundlePin
	Trusted    []localBundle
	// Local opaque root identities, separate from portable repository IDs.
	Before, Now map[string]string
	Mappings    []mapping
}

// Keep provenance in the protected review even when the same triple
// appears at different positions in the two documents.
type edgeSupport struct {
	Accepted                  bool
	Digest, Pointer, Evidence string
}
type finding struct {
	Relation                      string
	Support                       []edgeSupport
	Reason                        reason
	Repository, Component, Target string
}
type assessment struct {
	Outcome                       disposition
	Changes                       comparison
	Findings                      []finding
	PreviousPolicy, CurrentPolicy string
	PreviousBundle, CurrentBundle localBundle
	InvalidatesApproval           bool
}

func (a *assessment) note(level disposition, f finding) {
	// A partial proposal depends on its isolated target. Withdrawing
	// that target restores the pending file review at both levels.
	if a.Changes.Preview != "" {
		a.Changes.Preview = ""
		a.Changes.Outcome = review
		if a.Outcome != blocked {
			a.Outcome = review
		}
	}
	a.Findings = append(a.Findings, f)
	if level == blocked || level == review && a.Outcome != blocked || a.Outcome == unchanged {
		a.Outcome = level
	}
	a.InvalidatesApproval = true
}

func (v contextView) bundles() (localBundle, localBundle, bool) {
	available := make(map[string]localBundle)
	digests := map[string]bool{}
	for _, item := range v.Trusted {
		p := item.Pin
		if p.Version == "" || !pin.MatchString(p.Digest) || item.Retrospective == "" {
			return localBundle{}, localBundle{}, false
		}
		if _, duplicate := available[p.Version]; duplicate || digests[p.Digest] {
			return localBundle{}, localBundle{}, false
		}
		available[p.Version] = item
		digests[p.Digest] = true
	}
	selected := v.Accepted
	if v.Requested != nil {
		selected = *v.Requested
	}
	prev, ok := available[v.Accepted.Version]
	next, found := available[selected.Version]
	return prev, next, ok && found && prev.Pin == v.Accepted && next.Pin == selected
}

func validBindings(roots map[string]bool, ids map[string]string) bool {
	if len(ids) != len(roots) {
		return false
	}
	seen := map[string]bool{}
	for repo := range roots {
		id := ids[repo]
		if id == "" || seen[id] {
			return false
		}
		seen[id] = true
	}
	return true
}

// Only explicit one-to-one moves from removed to newly observed identities
// can enter review. Even a valid pair never rewrites an edge or a grant.
func validMappings(pairs []mapping, old, next index, accepted image) bool {
	if len(pairs) == 0 {
		return true
	}
	// A scan can have gaps. Even a manually removed node retains its
	// accepted identity until a separate reviewed baseline change.
	doc := document(accepted.Raw, "Catalog")
	spec, _ := doc["spec"].(object)
	nodes, ok := spec["components"].([]any)
	if !ok {
		return false
	}
	reserved := map[string]bool{}
	for _, row := range nodes {
		node, _ := row.(object)
		id, _ := node["id"].(string)
		if !pin.MatchString(id) || reserved[id] {
			return false
		}
		reserved[id] = true
	}
	from, to := map[string]bool{}, map[string]bool{}
	for _, pair := range pairs {
		_, survives := next.components[pair.From]
		_, occupied := old.components[pair.To]
		if from[pair.From] || to[pair.To] || survives || occupied || reserved[pair.To] || old.components[pair.From] == "" || next.components[pair.To] == "" {
			return false
		}
		source := old.facts[key{pair.From, old.components[pair.From]}]
		target := next.facts[key{pair.To, next.components[pair.To]}]
		if source.Stack == "mise" || target.Stack == "mise" {
			return false
		}
		from[pair.From], to[pair.To] = true, true
	}
	return true
}

// A pin change is explainable here only after matching the fresh scan
// against authoritative policy and the explicitly selected local bundle.
// The earlier classifiers still fail closed on unverified pin changes.
func assess(b *baseline, files snapshots, fresh scan, v contextView) assessment {
	var a assessment
	stop := func(why reason) assessment { a.note(blocked, finding{Reason: why}); return a }
	if !files.Safe || !files.Owned {
		return stop(incomplete)
	}
	missingHistory := b == nil || b.Revision == ""
	if missingHistory {
		a.note(review, finding{Reason: adoptionRequired})
	}
	p := v.Policy
	a.CurrentPolicy = p.Digest
	if !missingHistory {
		a.PreviousPolicy = b.Scan.Policy
	}
	if p.OrganizationRequired && !p.OrganizationBound || p.Digest != fresh.Policy {
		a.note(blocked, finding{Reason: policyUnavailable})
	}
	if d := v.Deployment; d != nil && (d.Revoked || !d.Eligible || d.Policy != p.Digest) {
		a.note(blocked, finding{Reason: readinessDenied})
	}
	next, ready := normalize(fresh)
	if !ready || !validBindings(next.roots, v.Now) {
		a.note(blocked, finding{Reason: incomplete})
	}
	if missingHistory {
		// Without a baseline the drift classifier cannot run. Normalization
		// checks shape only, so retain its observation denials here as well.
		for _, f := range next.facts {
			if f.State == denied || f.State == unsupported {
				a.note(blocked, finding{Reason: incomplete})
				break
			}
		}
		a.checkPractices(p, files.Current[profileFile])
		a.orderFindings()
		return a
	}
	if a.Outcome == blocked {
		return a
	}
	old, ok := normalize(b.Scan)
	if !ok || !validBindings(old.roots, v.Before) {
		return stop(incomplete)
	}
	a.PreviousBundle.Pin = v.Accepted
	a.CurrentBundle.Pin = v.Accepted
	if v.Requested != nil {
		a.CurrentBundle.Pin = *v.Requested
	}
	prev, chosen, found := v.bundles()
	if !found || prev.Pin.Digest != b.Scan.Bundle || chosen.Pin.Digest != fresh.Bundle {
		return stop(bundleUnavailable)
	}
	a.PreviousBundle, a.CurrentBundle = prev, chosen
	if digest(files.Accepted[catalogFile].Raw) != b.Config.Digests[catalogFile] {
		return stop(incomplete)
	}
	if !validMappings(v.Mappings, old, next, files.Accepted[catalogFile]) {
		return stop(invalidMapping)
	}

	// Compare the originals under the checked pins on a private copy only.
	checked := *b
	checked.Scan.Policy, checked.Scan.Bundle = p.Digest, chosen.Pin.Digest
	a.Changes = compareEdits(&checked, files, fresh)
	a.Outcome = a.Changes.Outcome
	a.InvalidatesApproval = a.Outcome != unchanged
	if a.Outcome == blocked {
		return a
	}
	if a.PreviousPolicy != a.CurrentPolicy {
		a.note(propose, finding{Reason: policyChanged})
	}
	if prev != chosen {
		a.note(propose, finding{Reason: bundleChanged})
	}
	a.checkPractices(p, files.Current[profileFile])
	for repo, id := range v.Now {
		if before, exists := v.Before[repo]; exists && before != id {
			a.note(review, finding{Reason: rebindRequired, Repository: repo})
		}
	}
	for _, pair := range v.Mappings {
		a.note(review, finding{Reason: mappingRequired, Repository: old.facts[key{pair.From, old.components[pair.From]}].Repository, Component: pair.From, Target: pair.To})
	}
	a.checkEdges(files, next)
	a.orderFindings()
	return a
}

func (a *assessment) checkPractices(p policyView, current image) {
	if !p.PracticesEligible {
		a.note(blocked, finding{Reason: practiceDenied})
	}
	if current.Absent {
		if current.Raw != "" {
			a.note(blocked, finding{Reason: incomplete})
		}
		return
	}
	profile := document(current.Raw, "Profile")
	if profile == nil {
		a.note(blocked, finding{Reason: incomplete})
		return
	}
	choices := managers(profile)
	if choices == nil {
		a.note(blocked, finding{Reason: incomplete})
		return
	}
	for k, c := range choices {
		if !slices.Contains(p.Allowed[k], c.value) {
			a.note(blocked, finding{Reason: forbiddenChoice, Repository: c.repository, Component: k.Component})
		}
	}
}

func (a *assessment) orderFindings() {
	slices.SortFunc(a.Findings, func(x, y finding) int {
		return cmp.Or(cmp.Compare(x.Repository, y.Repository), cmp.Compare(x.Component, y.Component), cmp.Compare(x.Relation, y.Relation), cmp.Compare(x.Target, y.Target), cmp.Compare(x.Reason, y.Reason))
	})
}

// Keep unresolved declarations visible even if the current file dropped
// them. Return only review findings, never a graph with stale endpoints.
func (a *assessment) checkEdges(files snapshots, next index) {
	live := map[string]bool{}
	if current := files.Current[catalogFile]; !current.Absent {
		doc := document(current.Raw, "Catalog")
		nodes, ok := doc["spec"].(object)["components"].([]any)
		if !ok {
			a.note(blocked, finding{Reason: incomplete})
			return
		}
		ids := map[string]bool{}
		for _, row := range nodes {
			node, _ := row.(object)
			id, _ := node["id"].(string)
			if !pin.MatchString(id) || ids[id] {
				a.note(blocked, finding{Reason: incomplete})
				return
			}
			ids[id] = true
			f := next.facts[key{id, next.components[id]}]
			live[id] = f != nil && f.State == observed && f.Stack != "mise" && node["repository"] == f.Repository && node["stack"] == f.Stack && node["path"] == path.Dir(f.Path)
		}
	}
	type triple struct{ source, relation, target string }
	positions := map[triple]int{}
	for version, img := range []image{files.Accepted[catalogFile], files.Current[catalogFile]} {
		if img.Absent {
			continue
		}
		doc := document(img.Raw, "Catalog")
		spec := doc["spec"].(object)
		rows, ok := spec["relationships"].([]any)
		if !ok {
			a.note(blocked, finding{Reason: incomplete})
			return
		}
		docDigest := digest(img.Raw)
		for idx, row := range rows {
			edge, _ := row.(object)
			from, _ := edge["source"].(string)
			to, _ := edge["target"].(string)
			relation, _ := edge["relation"].(string)
			evidence, _ := edge["evidence"].(string)
			if !pin.MatchString(from) || !pin.MatchString(to) || relation == "" || evidence == "" {
				a.note(blocked, finding{Reason: incomplete})
				return
			}
			if live[from] && live[to] {
				continue
			}
			k := triple{from, relation, to}
			pos, exists := positions[k]
			if !exists {
				pos = len(a.Findings)
				positions[k] = pos
				a.note(review, finding{Reason: unresolved, Component: from, Relation: relation, Target: to})
			}
			ref := edgeSupport{Accepted: version == 0, Digest: docDigest, Pointer: fmt.Sprintf("/spec/relationships/%d", idx), Evidence: evidence}
			a.Findings[pos].Support = append(a.Findings[pos].Support, ref)
		}
	}
}
