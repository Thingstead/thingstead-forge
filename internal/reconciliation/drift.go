// Package reconciliation compares trusted local projections. It has no
// repository handles, grant store, plan approval or publication capability.
package reconciliation

import (
	"cmp"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
)

type disposition string

const (
	unchanged disposition = "unchanged"
	propose   disposition = "propose"
	review    disposition = "review"
	blocked   disposition = "blocked"
)

type reason string

const (
	incomplete       reason = "incomplete-or-unsafe"
	adoptionRequired reason = "binding-and-adoption"
	filesChanged     reason = "managed-files-changed"
	pinsChanged      reason = "pins-changed"
	bindingAdded     reason = "binding-added"
	scopeLost        reason = "scope-lost"
	nodeAdded        reason = "node-added"
	practiceAdded    reason = "practice-added"
	mappingRequired  reason = "mapping-required"
	evidenceLost     reason = "evidence-lost"
	factsChanged     reason = "evidence-changed"
)

type observation string

const (
	observed    observation = "observed"
	missing     observation = "missing"
	denied      observation = "denied"
	unsupported observation = "unsupported"
	unset       observation = "unset"
)

// The coordinator supplies a complete projection of explicitly rebound
// roots. Authorization here attests to inspection only. No grant is copied.
type root struct {
	Repository           string
	Authorized, Complete bool
}
type source struct{ Path, Digest string }
type fact struct {
	Repository, Stack, Path, Practice string
	State                             observation
	Values                            []string
	Sources                           []source
}
type key struct{ Component, Practice string }

func (f fact) id() string {
	// SF-20 identity uses the logical manifest path, never a machine path.
	b, _ := json.Marshal([3]string{f.Repository, f.Stack, f.Path})
	return fmt.Sprintf("%x", sha256.Sum256(b))
}

type scan struct {
	Roots          []root
	Facts          []fact
	Policy, Bundle string
}
type configuration struct {
	Safe, Owned bool
	// Digests of exact bytes in catalog, profile and workspace order.
	Digests [3]string
}
type baseline struct {
	Revision  string
	Config    configuration
	Scan      scan
	Overrides map[key]string
}

type delta struct {
	Repository, Component, Practice, Path string
	Reason                                reason
	Previous, Fresh                       *fact
	Override                              string
}
type result struct {
	Outcome disposition
	Changes []delta
}

func hold(out disposition, why reason) result { return result{out, []delta{{Reason: why}}} }

var pin = regexp.MustCompile("^[0-9a-f]{64}$")
var relative = regexp.MustCompile("^[A-Za-z0-9_.-]+(/[A-Za-z0-9_.-]+)*$")

func portable(p string) bool {
	if !relative.MatchString(p) {
		return false
	}
	for _, part := range strings.Split(p, "/") {
		if part == "." || part == ".." {
			return false
		}
	}
	return true
}

// Practices share one component identity. Anchor its single addition to
// the first observed practice in lexical order, independent of input order.
type index struct {
	components map[string]string
	roots      map[string]bool
	facts      map[key]*fact
}

func compareSource(a, b source) int {
	return cmp.Or(cmp.Compare(a.Path, b.Path), cmp.Compare(a.Digest, b.Digest))
}

func lockManager(name string) string {
	switch name {
	case "package-lock.json":
		return "npm"
	case "pnpm-lock.yaml":
		return "pnpm"
	case "yarn.lock":
		return "yarn"
	case "bun.lock", "bun.lockb":
		return "bun"
	}
	return ""
}

// SF-21 supplies content digests except for these presence-only markers.
// A neighboring module or package cannot lend its lock to this fact.
func validReference(f *fact, ref source) bool {
	if !portable(ref.Path) {
		return false
	}
	switch name := path.Base(ref.Path); {
	case name == "go.sum":
		return f.Stack == "go" && path.Base(f.Path) == "go.mod" && path.Dir(ref.Path) == path.Dir(f.Path) && ref.Digest == ""
	case lockManager(name) != "":
		return f.Stack == "node" && path.Base(f.Path) == "package.json" && path.Dir(ref.Path) == path.Dir(f.Path) && ref.Digest == ""
	default:
		return pin.MatchString(ref.Digest)
	}
}

// Normalize sets on private copies so neither a reordered scan nor a
// consumer modifying a returned delta can change the accepted snapshot.
func normalize(s scan) (index, bool) {
	x := index{components: map[string]string{}, roots: map[string]bool{}, facts: map[key]*fact{}}
	if len(s.Roots) == 0 || !pin.MatchString(s.Policy) || !pin.MatchString(s.Bundle) {
		return index{}, false
	}
	for _, r := range s.Roots {
		if !r.Authorized || !r.Complete || !portable(r.Repository) || x.roots[r.Repository] {
			return index{}, false
		}
		x.roots[r.Repository] = true
	}
	for _, f := range s.Facts {
		if !x.roots[f.Repository] || !portable(f.Path) || !portable(f.Stack) || !portable(f.Practice) {
			return index{}, false
		}
		switch f.State {
		case observed:
			if len(f.Values) == 0 || len(f.Sources) == 0 {
				return index{}, false
			}
		case missing, denied, unsupported, unset:
			if len(f.Values) != 0 {
				return index{}, false
			}
		default:
			return index{}, false
		}
		f.Values = append([]string(nil), f.Values...)
		slices.Sort(f.Values)
		f.Values = slices.Compact(f.Values)
		if slices.Contains(f.Values, "") {
			return index{}, false
		}
		k := key{f.id(), f.Practice}
		if prev := x.facts[k]; prev != nil {
			if prev.State != f.State || !slices.Equal(prev.Values, f.Values) {
				return index{}, false
			}
			f.Sources = slices.Concat(prev.Sources, f.Sources)
		} else {
			f.Sources = append([]source(nil), f.Sources...)
		}
		x.facts[k] = &f
		first := x.components[k.Component]
		if f.State == observed && (first == "" || f.Practice < first) {
			first = f.Practice
		}
		x.components[k.Component] = first
	}
	// Validate after coalescing, so split provenance is independent of order.
	refs := map[[2]string]string{}
	for _, f := range x.facts {
		slices.SortFunc(f.Sources, compareSource)
		f.Sources = slices.Compact(f.Sources)
		manifest := false
		for i, ref := range f.Sources {
			if !validReference(f, ref) || i > 0 && ref.Path == f.Sources[i-1].Path {
				return index{}, false
			}
			where := [2]string{f.Repository, ref.Path}
			if prior, exists := refs[where]; exists && prior != ref.Digest {
				return index{}, false
			}
			refs[where] = ref.Digest
			if ref.Path == f.Path && ref.Digest != "" {
				manifest = true
			}
		}
		if f.State == observed && !manifest {
			return index{}, false
		}
	}
	return x, true
}

func (c configuration) valid() bool {
	if !c.Safe || !c.Owned {
		return false
	}
	for _, d := range c.Digests {
		if !pin.MatchString(d) {
			return false
		}
	}
	return true
}

func (r *result) add(level disposition, d delta) {
	if level == blocked || level == review && r.Outcome != blocked || r.Outcome == unchanged {
		r.Outcome = level
	}
	r.Changes = append(r.Changes, d)
}

func markers(f *fact) []string {
	var paths []string
	for _, ref := range f.Sources {
		if ref.Digest == "" {
			paths = append(paths, ref.Path)
		}
	}
	return paths
}

// A pure loss is unresolved even if a declaration keeps the same value.
// A single lock replaced by another with a new observed choice remains
// a change in evidence. An existing override still requires review.
func lostMarker(prev, fresh *fact) bool {
	old, next := markers(prev), markers(fresh)
	if fresh.Stack == "node" && fresh.Practice == "manager" && len(old) == 1 && len(next) == 1 &&
		len(prev.Values) == 1 && len(fresh.Values) == 1 && prev.Values[0] != fresh.Values[0] &&
		lockManager(path.Base(old[0])) == prev.Values[0] && lockManager(path.Base(next[0])) == fresh.Values[0] {
		return false
	}
	for _, p := range old {
		if !slices.Contains(next, p) {
			return true
		}
	}
	return false
}

type family struct{ repository, stack string }

// Identify possible moves by component membership, never practice churn.
func disappeared(from, to index) map[family]bool {
	out := make(map[family]bool)
	for k, f := range from.facts {
		if _, exists := to.components[k.Component]; !exists {
			out[family{f.Repository, f.Stack}] = true
		}
	}
	return out
}

func classify(b *baseline, current configuration, fresh scan) result {
	if !current.Safe {
		return hold(blocked, incomplete)
	}
	if b == nil || b.Revision == "" {
		return hold(review, adoptionRequired)
	}
	old, ok := normalize(b.Scan)
	next, ready := normalize(fresh)
	if !ok || !ready || !b.Config.valid() || !current.valid() {
		return hold(blocked, incomplete)
	}
	if b.Scan.Policy != fresh.Policy || b.Scan.Bundle != fresh.Bundle {
		return hold(blocked, pinsChanged)
	}
	for _, f := range old.facts {
		if f.State == denied || f.State == unsupported {
			return hold(blocked, incomplete)
		}
	}
	for k, value := range b.Overrides {
		if old.facts[k] == nil || value == "" {
			return hold(blocked, incomplete)
		}
	}
	r := result{Outcome: unchanged}
	if b.Config != current {
		r.add(review, delta{Reason: filesChanged})
	}
	// Carry each affected choice on its original identity. A repository
	// without overrides still gets one explicit scope-loss notice.
	explained := map[string]bool{}
	for k, value := range b.Overrides {
		f := old.facts[k]
		if !next.roots[f.Repository] {
			r.add(review, delta{Repository: f.Repository, Component: k.Component, Practice: k.Practice, Path: f.Path, Reason: scopeLost, Previous: f, Override: value})
			explained[f.Repository] = true
		}
	}
	for repo := range old.roots {
		if !next.roots[repo] && !explained[repo] {
			r.add(review, delta{Repository: repo, Reason: scopeLost})
		}
	}
	for repo := range next.roots {
		if !old.roots[repo] {
			r.add(propose, delta{Repository: repo, Reason: bindingAdded})
		}
	}
	// A disappearance paired with an addition is a mapping question.
	// Never pair identities or transfer ownership by content similarity.
	lost, added := disappeared(old, next), disappeared(next, old)
	for k, f := range old.facts {
		if !next.roots[f.Repository] || next.facts[k] != nil {
			continue
		}
		why := evidenceLost
		if _, remains := next.components[k.Component]; !remains && added[family{f.Repository, f.Stack}] {
			why = mappingRequired
		}
		r.add(review, delta{f.Repository, k.Component, k.Practice, f.Path, why, f, nil, b.Overrides[k]})
	}
	for k, f := range next.facts {
		prev := old.facts[k]
		_, known := old.components[k.Component]
		d := delta{f.Repository, k.Component, k.Practice, f.Path, factsChanged, prev, f, b.Overrides[k]}
		switch {
		case f.State == denied || f.State == unsupported:
			d.Reason = incomplete
			r.add(blocked, d)
		case f.State == missing:
			d.Reason = evidenceLost
			r.add(review, d)
		case !known && lost[family{f.Repository, f.Stack}]:
			d.Reason = mappingRequired
			r.add(review, d)
		case prev == nil && f.State == unset:
			r.add(review, d)
		case prev == nil:
			d.Reason = practiceAdded
			if !known && next.components[k.Component] == k.Practice {
				d.Reason = nodeAdded
			}
			r.add(propose, d)
		case lostMarker(prev, f):
			d.Reason = evidenceLost
			r.add(review, d)
		case f.State != prev.State || !slices.Equal(f.Values, prev.Values) || !slices.Equal(f.Sources, prev.Sources):
			if d.Override != "" || f.State == unset {
				r.add(review, d)
			} else {
				r.add(propose, d)
			}
		}
	}
	slices.SortFunc(r.Changes, func(a, b delta) int {
		return cmp.Or(cmp.Compare(a.Repository, b.Repository), cmp.Compare(a.Component, b.Component), cmp.Compare(a.Practice, b.Practice), cmp.Compare(a.Path, b.Path))
	})
	return r
}
