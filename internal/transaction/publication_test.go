package transaction

import (
	"crypto/sha256"
	"fmt"
	"maps"
	"slices"
	"testing"
)

// The private rehearsal shares one store with staging. File names index
// synthetic handles only. Hooks model external changes at exact boundaries.
type rehearsal struct {
	checkEvidence    func() bool
	operationFlushes int
	*vault
	dir                                 *stageDirectory
	disk                                map[string]document
	prior                               outputs
	approved                            intent
	parents, expectedParents            [2]string
	schema                              [3]string // exact schema-checked fixture documents including references
	before                              func(string)
	progressLog                         []document
	verified, baseline                  *receipt
	writes, flushes, revisions, reloads int
}

func (p *rehearsal) step(name string) bool {
	if p.before != nil {
		p.before(name)
	}
	return p.access(name) && p.fault != name && (p.checkEvidence == nil || p.checkEvidence())
}

func (p *rehearsal) authorized(b binding, roots []root) bool {
	now := p.dir.now
	return p.parents == p.expectedParents && p.ready() && now.Granted && now.Protected && now.Contained && now.Owned && now.Conditional && now.Current.binding == b && slices.Equal(now.Current.Roots, roots)
}

func (p *rehearsal) matches(x image) bool {
	old, exists := p.disk[x.State.Path]
	if x.State.Absent {
		return !exists
	}
	return exists && old.State == x.State && old.Bytes == x.Before && old.Digest == x.OldDigest
}

// Compare the whole sealed record and private staging with the writer's
// independent copy at each effect. A matching operation ID is insufficient.
func (p *rehearsal) intact(j intent) bool {
	d := p.durable
	return d != nil && d.Operation == j.Operation && d.Predecessor == j.Predecessor &&
		slices.Equal(d.Roots, j.Roots) && slices.Equal(d.Images, j.Images) &&
		slices.Equal(p.private[j.Operation], j.Images)
}

func (p *rehearsal) prepare(j intent) (outputs, bool) {
	if !p.step("prepare") || p.baseline != nil || !p.intact(j) {
		return outputs{}, false
	}
	for _, x := range j.Images {
		if !p.matches(x) {
			return outputs{}, false
		}
	}
	for i, path := range paths {
		if p.disk[path] != p.prior[i] {
			return outputs{}, false
		}
	}
	p.operationFlushes = 0
	p.approved = j
	return p.prior, true
}

func (p *rehearsal) replace(op uint64, x image) (fileState, bool) {
	// The simulated compare and effect have no interleaving point.
	j := p.approved
	i := len(p.progressLog)
	if !p.step("replace "+x.State.Path) || op != j.Operation || !p.intact(j) ||
		i >= len(j.Images) || j.Images[i] != x || sha256.Sum256([]byte(x.After)) != x.NewDigest ||
		!p.authorized(j.Predecessor, j.Roots) || !p.matches(x) {
		return fileState{}, false
	}
	f := x.State
	if f.Absent {
		f.Mode = 0600
		if p.parents[0] == "" {
			p.parents[0] = p.durable.Predecessor.Workspace + "/config"
		}
		f.Parent = p.parents[0]
		if f.Path == paths[1] {
			if p.parents[1] == "" {
				p.parents[1] = p.durable.Predecessor.Workspace + "/profiles"
			}
			f.Parent = p.parents[1]
		}
		p.expectedParents = p.parents
	}
	f.File = fmt.Sprintf("new-%d-%d", op, i)
	f.Absent = false
	f.MissingParents = 0
	f.Regular, f.Owned, f.Supported = true, true, true
	f.Links = 1
	p.disk[f.Path] = document{f, x.After, sha256.Sum256([]byte(x.After))}
	p.writes++
	if !p.step("sync") {
		return fileState{}, false
	}
	p.flushes++
	p.operationFlushes++
	return f, true
}

func (p *rehearsal) progress(op uint64, d document) bool {
	if !p.step("progress") || op != p.approved.Operation || !p.intact(p.approved) || p.operationFlushes != len(p.progressLog)+1 {
		return false
	}
	p.progressLog = append(p.progressLog, d)
	return true
}

func (p *rehearsal) reload() (outputs, bool) {
	var out outputs
	for i, path := range paths {
		if !p.step("reload " + path) {
			return outputs{}, false
		}
		d := p.disk[path]
		if !d.State.Regular || !d.State.Owned || !d.State.UniqueName || d.State.Links != 1 {
			return outputs{}, false
		}
		p.reloads++
		if d.Bytes != p.schema[i] {
			return outputs{}, false
		}
		out[i] = d
	}
	return out, true
}

func (p *rehearsal) live(r receipt) bool {
	if !p.authorized(r.Review, r.Roots) {
		return false
	}
	for i, path := range paths {
		if p.disk[path] != r.Outputs[i] {
			return false
		}
	}
	return true
}

func (p *rehearsal) current(r receipt) bool {
	j := p.approved
	if !p.live(r) || !p.intact(j) || r.Operation != j.Operation || r.Review != j.Predecessor ||
		!slices.Equal(r.Roots, j.Roots) || len(p.progressLog) != len(j.Images) {
		return false
	}
	for i, x := range j.Images {
		d := p.progressLog[i]
		if d.State.Path != x.State.Path || d.Bytes != x.After || d.Digest != x.NewDigest || p.disk[x.State.Path] != d {
			return false
		}
	}
	return true
}

func (p *rehearsal) mark(r receipt) bool {
	if !p.step("mark") || !p.current(r) || p.verified != nil {
		return false
	}
	p.verified = &r
	return true
}

func (p *rehearsal) commit(r receipt) bool {
	if !p.step("commit") || !p.current(r) || p.baseline != nil || !r.matches(p.verified) {
		return false
	}
	p.baseline = &r
	p.revisions++
	return true
}

func (p *rehearsal) retire(r receipt) bool {
	if !p.step("retire") || !p.current(r) || !r.matches(p.verified) || !r.matches(p.baseline) {
		return false
	}
	p.durable = nil
	p.approved = intent{}
	return true
}

func (p *rehearsal) accepted() (receipt, bool) {
	if !p.ready() || p.baseline == nil {
		return receipt{}, false
	}
	return p.baseline.clone(), true
}

func (p *rehearsal) confirm(r receipt) bool {
	// Single synthetic critical section after the last possible interleaving.
	return p.step("confirm") && !p.pending() && !p.dir.unfinished() &&
		r.matches(p.baseline) && r.matches(p.verified) && p.live(r)
}

func publicationFixture(t *testing.T, update bool) (*authority, *rehearsal) {
	t.Helper()
	a, d, v := stagingFixture(t, update)
	p := &rehearsal{vault: v, dir: d, disk: map[string]document{}}
	for i, key := range []string{"catalog", "engineering", "configured"} {
		body := raw(t, key)
		p.schema[i] = body
		if update {
			state := fileState{Path: paths[i], Parent: "dir-1/config", File: fmt.Sprint("original-", i), Regular: true, Owned: true, Supported: true, UniqueName: true, Links: 1, Mode: 0600}
			if i == 1 {
				state = d.now.Files[0]
				p.schema[i] = d.now.Current.Targets[0].After
			}
			p.prior[i] = document{state, body, sha256.Sum256([]byte(body))}
			p.disk[paths[i]] = p.prior[i]
		}
	}
	if update {
		p.parents = [2]string{"dir-1/config", "dir-1/profiles"}
		p.expectedParents = p.parents
	}
	a.store = p
	return a, p
}

func TestPublication(t *testing.T) {
	for n := 21; n <= 30; n++ {
		t.Run(fmt.Sprintf("SF-28-%02d", n), func(t *testing.T) {
			a, p := publicationFixture(t, n == 25)
			r := &p.dir.now.Current
			seed := document{State: fileState{Mode: 0640, File: "seed"}, Bytes: "preserve"}
			switch n {
			case 22:
				plan := object(t, "review-plan")
				delete(plan, "planDigest")
				plan["layout"] = "independent"
				r.Layout = "independent"
				r.Workspace = "external"
				a.workspace = r.Workspace
				for i := range r.Targets {
					r.Targets[i].Parent = "external/absent"
					p.dir.now.Files[i].Parent = "external/absent"
				}
				r.PlanDigest = digest(plan)
				p.disk["app/.tforge/project.yaml"] = seed
			case 23:
				p.disk["app/.tforge/project.yaml"] = seed
			case 24:
				p.disk[".tforge/nidavellir.yaml"] = seed
			case 25, 26:
				p.before = func(step string) {
					if step == "prepare" {
						path := paths[2]
						if n == 25 {
							path = paths[1]
						}
						d := p.disk[path]
						d.Bytes = "outside edit"
						d.Digest = sha256.Sum256([]byte(d.Bytes))
						p.disk[path] = d
					}
				}
			case 27:
				p.before = func(step string) {
					if step == "reload "+paths[0] {
						d := p.disk[paths[1]]
						d.Bytes += " "
						p.disk[paths[1]] = d
					}
				}
			case 28:
				p.fault = "reload " + paths[1]
			case 29:
				p.fault = "commit"
			}
			original := maps.Clone(p.disk)
			id := a.record(*r)
			got := a.apply(id)
			if a.apply(id) != stale {
				t.Fatal("approval replay")
			}
			t.Logf("result=%d writes=%d synced=%d progress=%d reads=%d pending=%t verified=%t revisions=%d", got, p.writes, p.flushes, len(p.progressLog), p.reloads, p.pending(), p.verified != nil, p.revisions)
			if n >= 25 && n <= 29 {
				if got != recoveryRequired || p.durable == nil || p.baseline != nil || p.revisions != 0 || (p.verified != nil) != (n == 29) || a.repeat() != recoveryRequired {
					t.Fatal("lost evidence or false completion")
				}
				if n <= 26 {
					path := paths[2]
					if n == 25 {
						path = paths[1]
					}
					d := original[path]
					d.Bytes = "outside edit"
					d.Digest = sha256.Sum256([]byte(d.Bytes))
					original[path] = d
					if p.writes != 0 || !maps.Equal(original, p.disk) {
						t.Fatal("external edit lost")
					}
				} else if p.writes != 3 || n == 27 && p.disk[paths[1]].Bytes != p.schema[1]+" " {
					t.Fatal("divergence lost")
				}
				return
			}
			if got != committed || p.pending() || p.baseline == nil || p.verified == nil || p.writes != 3 || p.flushes != 3 || p.reloads != 3 || p.revisions != 1 || len(p.progressLog) != 3 {
				t.Fatal("incomplete publication")
			}
			for i, path := range paths {
				doc := p.disk[path]
				if doc.Bytes != p.schema[i] || doc.State.Mode != 0600 || doc != p.baseline.Outputs[i] || doc != p.progressLog[i] {
					t.Fatal("output mismatch")
				}
				original[path] = doc
			}
			if p.parents != [2]string{r.Workspace + "/config", r.Workspace + "/profiles"} || !maps.Equal(original, p.disk) {
				t.Fatal("unrelated change")
			}
			if n == 30 {
				old := *p.baseline
				for range 2 {
					if a.repeat() != unchanged || p.writes != 3 || p.revisions != 1 || p.baseline.Operation != old.Operation || !maps.Equal(original, p.disk) {
						t.Fatal("repeat changed state")
					}
				}
			}
		})
	}
}

func TestPublicationBoundaries(t *testing.T) {
	for _, fault := range []string{"sync", "progress", "between", "mark", "retire", "revoked", "parent", "collision", "exposed", "late edit"} {
		t.Run(fault, func(t *testing.T) {
			a, p := publicationFixture(t, false)
			p.fault = fault
			p.before = func(step string) {
				if a.repeat() != stale {
					t.Fatal("second reader entered during apply")
				}
				if step == "replace "+paths[1] {
					switch fault {
					case "revoked":
						p.dir.now.Granted = false
					case "parent":
						p.parents[0] = "replaced"
					case "collision":
						p.disk[paths[1]] = document{Bytes: "external"}
					}
				}
				if fault == "between" && step == "progress" {
					p.dir.now.Granted = false
				}
				if fault == "exposed" && step == "progress" {
					p.exposed.Store(true)
				}
				if fault == "late edit" && step == "commit" {
					p.disk[paths[0]] = document{Bytes: "external"}
				}
			}
			if a.apply(a.record(p.dir.now.Current)) != recoveryRequired || p.durable == nil {
				t.Fatal("missing recovery hold")
			}
			if fault == "retire" {
				if p.revisions != 1 || p.baseline == nil || a.repeat() != recoveryRequired {
					t.Fatal("lost committed receipt")
				}
			} else if p.revisions != 0 || p.baseline != nil {
				t.Fatal("advanced on failure")
			}
			if fault == "collision" && p.disk[paths[1]].Bytes != "external" {
				t.Fatal("overwrote competing create")
			}
			if (fault == "parent" || fault == "between") && p.writes != 1 {
				t.Fatal("followed new parent")
			}
		})
	}
}

func TestPublicationUpdate(t *testing.T) {
	a, p := publicationFixture(t, true)
	if a.repeat() != stale || a.apply(a.record(p.dir.now.Current)) != committed || p.writes != 1 || p.reloads != 3 {
		t.Fatal("update failed")
	}
	for _, i := range []int{0, 2} {
		if p.disk[paths[i]] != p.prior[i] {
			t.Fatal("changed unrelated managed file")
		}
	}
	f := p.disk[paths[1]]
	if f.State.Mode != p.prior[1].State.Mode || f.State.File == p.prior[1].State.File || f.Bytes != p.schema[1] {
		t.Fatal("replacement mismatch")
	}
	p.dir.now.Granted = false
	if a.repeat() != stale || p.reloads != 3 {
		t.Fatal("reused old grant")
	}
	p.dir.now.Granted = true
	f.State.File = "replaced"
	p.disk[paths[1]] = f
	if a.repeat() != stale || p.writes != 1 || p.revisions != 1 {
		t.Fatal("ignored drift")
	}
}

func TestPublicationGuards(t *testing.T) {
	a, d, _ := stagingFixture(t, false)
	if a.apply(a.record(d.now.Current)) != unsafe || a.repeat() != unsafe {
		t.Fatal("staging-only store published")
	}
	a, p := publicationFixture(t, false)
	if publish(p, intent{}) != recoveryRequired {
		t.Fatal("missing intent")
	}
	p.dir.now.Current.Targets = p.dir.now.Current.Targets[:1]
	p.dir.now.Files = p.dir.now.Files[:1]
	if a.apply(a.record(p.dir.now.Current)) != recoveryRequired || p.writes != 0 {
		t.Fatal("incomplete set")
	}
	x := p.durable.Images[0]
	old := outputs{{State: fileState{Path: paths[0]}}}
	if covers(old, []image{x}) {
		t.Fatal("create over prior")
	}
	x.State.Absent = false
	if covers(outputs{}, []image{x}) {
		t.Fatal("update without prior")
	}
	if matchesLive(p, receipt{}) {
		t.Fatal("empty receipt")
	}
}

func TestPublicationImageIntegrity(t *testing.T) {
	for _, source := range []string{"journal", "private", "both", "digest"} {
		t.Run(source, func(t *testing.T) {
			a, p := publicationFixture(t, false)
			p.before = func(step string) {
				if step != "replace "+paths[1] {
					return
				}
				x := p.durable.Images[1]
				x.After = "unreviewed"
				switch source {
				case "journal":
					p.durable.Images[1] = x
				case "private":
					p.private[2][1] = x
				case "both":
					x.NewDigest = sha256.Sum256([]byte(x.After))
					p.durable.Images[1] = x
					p.private[2][1] = x
				case "digest":
					p.durable.Images[1].NewDigest = [32]byte{}
				}
			}
			if a.apply(a.record(p.dir.now.Current)) != recoveryRequired || p.durable == nil || p.verified != nil || p.baseline != nil ||
				p.writes != 1 || len(p.progressLog) != 1 || len(p.disk) != 1 || p.disk[paths[0]] != p.progressLog[0] {
				t.Fatal("changed image reached destination or prior evidence was lost")
			}
		})
	}
}

func TestPublicationRepeatSnapshot(t *testing.T) {
	for _, variant := range []string{"bytes", "identity", "mode", "receipt", "grant", "stable create", "stable update"} {
		t.Run(variant, func(t *testing.T) {
			a, p := publicationFixture(t, variant == "stable update")
			if a.apply(a.record(p.dir.now.Current)) != committed {
				t.Fatal("setup")
			}
			writes := p.writes
			expected := maps.Clone(p.disk)
			p.before = func(step string) {
				if step == "reload "+paths[2] {
					d := p.disk[paths[0]]
					switch variant {
					case "bytes":
						d.Bytes += " "
						d.Digest = sha256.Sum256([]byte(d.Bytes))
					case "identity":
						d.State.File = "replacement"
					case "mode":
						d.State.Mode = 0640
					}
					p.disk[paths[0]] = d
					expected[paths[0]] = d
				}
				if step == "confirm" {
					switch variant {
					case "receipt":
						p.baseline.Operation++
					case "grant":
						p.dir.now.Granted = false
					}
				}
			}
			want := stale
			if variant == "stable create" || variant == "stable update" {
				want = unchanged
			}
			if got := a.repeat(); got != want || p.writes != writes || p.revisions != 1 || !maps.Equal(expected, p.disk) {
				t.Fatalf("repeat returned %d, want %d with no writes", got, want)
			}
		})
	}
}

func TestPublicationEvidenceIntegrity(t *testing.T) {
	for _, variant := range []string{"marker binding", "marker roots", "receipt binding", "receipt roots", "receipt outputs", "intent", "progress", "late edit"} {
		t.Run(variant, func(t *testing.T) {
			a, p := publicationFixture(t, false)
			original := p.dir.now.Current.clone()
			p.before = func(step string) {
				switch step {
				case "commit":
					switch variant {
					case "marker binding":
						p.verified.Review.PlanDigest = hash("other")
					case "marker roots":
						p.verified.Roots[0].Identity = "other"
					}
				case "retire":
					switch variant {
					case "receipt binding":
						p.baseline.Review.Revision = "other"
					case "receipt roots":
						p.baseline.Roots[0].Identity = "other"
					case "receipt outputs":
						p.baseline.Outputs[1].State.Mode = 0640
					case "intent":
						p.durable.Predecessor.PolicyDigest = hash("other")
					case "progress":
						p.progressLog[0].Bytes = "other"
					case "late edit":
						p.disk[paths[2]] = document{Bytes: "external"}
					}
				}
			}
			id := a.record(original)
			if a.apply(id) != recoveryRequired || p.durable == nil || p.verified == nil || !slices.Equal(p.durable.Roots, original.Roots) {
				t.Fatal("lost evidence")
			}
			if variant == "marker binding" || variant == "marker roots" {
				if p.baseline != nil || p.revisions != 0 {
					t.Fatal("advanced despite inconsistent marker")
				}
			} else if p.revisions != 1 || p.baseline == nil || !slices.Equal(p.verified.Roots, original.Roots) {
				t.Fatal("lost or aliased committed evidence")
			}
			before := maps.Clone(p.disk)
			if a.apply(id) != stale || a.repeat() != recoveryRequired || a.apply(a.record(original)) != recoveryRequired || !maps.Equal(before, p.disk) {
				t.Fatal("replayed held operation")
			}
		})
	}
}
