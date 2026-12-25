package transaction

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
)

// Model an independent protected record of the staged identities and
// predecessor. Native storage would need evidence of equivalent guarantees.
type recoverySeal struct {
	// The test adapter models a second protected copy of the reservation
	// and phase data, independent of the mutable journal and live tree.
	recoveryFacts
	review intent
}

type recoveryFacts struct {
	unsynced         [len(paths)]bool
	marked, advanced bool

	prior, planned outputs
	parents        [2]string
	restored       [len(paths)]bool
}

type crashStore struct {
	*rehearsal
	sealRecord *recoverySeal
	witness    *recoveryFacts
	undoLog    []string
}

func (c *crashStore) pending() bool {
	return c.witness != nil || c.sealRecord != nil || c.vault.pending()
}

// step calls this after any injected change, inside the same synthetic
// guard as the effect. Never refresh the witness from a reopened record.
func (c *crashStore) validEvidence() bool {
	r := c.sealRecord
	if r == nil || c.witness == nil || r.recoveryFacts != *c.witness ||
		c.quarantined != 0 || !c.intact(r.review) || c.prior != r.prior ||
		r.marked != (c.verified != nil) || r.advanced != (c.baseline != nil) {
		return false
	}
	if r.advanced {
		return r.marked && c.revisions == 1
	}
	return c.revisions == 0
}

func (c *crashStore) seal(j intent) bool {
	// The fixture reserves identities before the first rename, so progress
	// is never the sole evidence of ownership after a crash.
	rec := &recoverySeal{review: j.clone(), recoveryFacts: recoveryFacts{prior: c.prior, planned: c.prior, parents: c.parents}}
	for k, x := range j.Images {
		f := x.State
		i := slices.Index(paths[:], f.Path)
		if f.Absent {
			f.Parent = c.parents[0]
			if f.Parent == "" {
				f.Parent = j.Predecessor.Workspace + "/config"
			}
			if i == 1 {
				f.Parent = c.parents[1]
				if f.Parent == "" {
					f.Parent = j.Predecessor.Workspace + "/profiles"
				}
			}
			f.Mode = 0600
		}
		f.File = fmt.Sprintf("new-%d-%d", j.Operation, k)
		f.Absent = false
		f.MissingParents = 0
		f.Regular = true
		f.Owned = true
		f.Supported = true
		f.Links = 1
		rec.planned[i] = document{f, x.After, x.NewDigest}
	}
	ok := c.vault.seal(j)
	if c.durable != nil {
		c.sealRecord = rec
		facts := rec.recoveryFacts
		c.witness = &facts
		c.checkEvidence = c.validEvidence
	}
	return ok
}

func (c *crashStore) mark(r receipt) bool {
	if c.sealRecord == nil || !c.rehearsal.mark(r) {
		return false
	}
	c.sealRecord.marked = true
	c.witness.marked = true
	return true
}

func (c *crashStore) commit(r receipt) bool {
	if c.sealRecord == nil || !c.sealRecord.marked || c.sealRecord.advanced || !c.rehearsal.commit(r) {
		return false
	}
	c.sealRecord.advanced = true
	c.witness.advanced = true
	return true
}

func copyReceipt(r *receipt) *receipt {
	if r == nil {
		return nil
	}
	out := r.clone()
	return &out
}

func (c *crashStore) snapshot() (restart, bool) {
	if !c.step("snapshot") || !c.validEvidence() {
		return restart{}, false
	}
	rec := c.sealRecord
	j := rec.review.clone()
	if !c.authorized(j.Predecessor, j.Roots) {
		return restart{}, false
	}
	s := restart{Journal: j, Parents: rec.parents, Revisions: c.revisions, Prior: c.prior, Planned: rec.planned, Progress: slices.Clone(c.progressLog), Verified: copyReceipt(c.verified), Committed: copyReceipt(c.baseline)}
	for i, path := range paths {
		d, exists := c.disk[path]
		if exists && (!d.State.Regular || !d.State.UniqueName || !d.State.Owned || d.State.Links != 1) {
			return restart{}, false
		}
		if rec.restored[i] && d != s.Prior[i] {
			return restart{}, false
		}
		s.Live[i] = d
	}
	// Rehydrate the publication adapter only from checked protected evidence.
	c.approved = j.clone()
	return s, true
}

func (c *crashStore) canRestore(s restart) bool {
	if !c.ready() || !c.validEvidence() || c.sealRecord.parents != s.Parents || !c.intact(s.Journal) ||
		c.sealRecord.marked || c.sealRecord.advanced || !c.authorized(s.Journal.Predecessor, s.Journal.Roots) ||
		c.prior != s.Prior || c.sealRecord.planned != s.Planned || !slices.Equal(c.progressLog, s.Progress) {
		return false
	}
	for i, path := range paths {
		if d, exists := c.disk[path]; exists != (s.Live[i] != (document{})) || d != s.Live[i] {
			return false
		}
	}
	return true
}

// A visible preimage alone does not establish that its flush succeeded.
// Finish the interrupted flush before more restoration or retirement.
func (c *crashStore) resumeSync(s restart) bool {
	if !c.validEvidence() {
		return false
	}
	for i, dirty := range c.witness.unsynced {
		if !dirty {
			continue
		}
		if !c.step("resume sync") || !c.canRestore(s) {
			return false
		}
		if s.Live[i] == s.Prior[i] {
			c.finishSync(i)
		}
	}
	return true
}

func (c *crashStore) finishSync(i int) {
	c.sealRecord.unsynced[i], c.witness.unsynced[i] = false, false
	c.sealRecord.restored[i], c.witness.restored[i] = true, true
}

func (c *crashStore) restore(s restart, i int) bool {
	if !c.resumeSync(s) || !c.step("restore "+paths[i]) || !c.canRestore(s) || s.Live[i] != s.Planned[i] {
		return false
	}
	c.sealRecord.unsynced[i], c.witness.unsynced[i] = true, true
	if s.Prior[i] == (document{}) {
		delete(c.disk, paths[i])
	} else {
		c.disk[paths[i]] = s.Prior[i]
	}
	c.undoLog = append(c.undoLog, paths[i])
	if !c.step("restore sync") {
		return false
	}
	c.finishSync(i)
	return true
}

func (c *crashStore) clear(s restart) bool {
	if !c.resumeSync(s) || !c.step("clear") || !c.canRestore(s) || s.Live != s.Prior {
		return false
	}
	// This in-memory tree models guarded empty-directory removal. Never
	// search or recursively remove a real directory.
	for i := 1; i >= 0; i-- {
		if c.sealRecord.parents[i] != "" || c.parents[i] == "" {
			continue
		}
		prefix := ".tforge/"
		if i == 1 {
			prefix += "profiles/"
		} else if c.parents[1] != "" {
			continue
		}
		empty := true
		for path := range c.disk {
			if strings.HasPrefix(path, prefix) {
				empty = false
				break
			}
		}
		if empty {
			c.parents[i] = ""
			c.expectedParents[i] = ""
		}
	}
	if !c.step("clear sync") || !c.canRestore(s) {
		return false
	}
	delete(c.private, s.Journal.Operation)
	c.durable = nil
	c.sealRecord = nil
	c.witness = nil
	c.checkEvidence = nil
	c.progressLog = nil
	c.approved = intent{}
	return true
}

func (c *crashStore) retire(r receipt) bool {
	if !c.rehearsal.retire(r) {
		return false
	}
	c.sealRecord = nil
	c.witness = nil
	c.checkEvidence = nil
	return true
}

// Start with fresh admission state and a fresh observation. Retain the
// synthetic filesystem and protected data only. No old approval table,
// hooks, open writer, in-flight approved copy or failure injection survives.
func reopen(c *crashStore) (*authority, *crashStore) {
	d := &stageDirectory{now: c.dir.now}
	d.now.Current = d.now.Current.clone()
	d.now.Files = slices.Clone(d.now.Files)
	v := &vault{allocated: c.allocated, spent: maps.Clone(c.spent), private: map[uint64][]image{}, quarantined: c.quarantined}
	v.exposed.Store(c.exposed.Load())
	for op, items := range c.private {
		v.private[op] = slices.Clone(items)
	}
	if c.durable != nil {
		j := c.durable.clone()
		v.durable = &j
	}
	p := &rehearsal{vault: v, dir: d, disk: maps.Clone(c.disk), prior: c.prior, parents: c.parents, expectedParents: c.expectedParents,
		schema: c.schema, progressLog: slices.Clone(c.progressLog), verified: copyReceipt(c.verified), baseline: copyReceipt(c.baseline), revisions: c.revisions}
	next := &crashStore{rehearsal: p}
	if c.witness != nil {
		facts := *c.witness
		next.witness = &facts
		next.checkEvidence = next.validEvidence
	}
	if c.sealRecord != nil {
		rec := *c.sealRecord
		rec.review = rec.review.clone()
		next.sealRecord = &rec
	}
	return &authority{workspace: d.now.Current.Workspace, guard: d, store: next}, next
}

func interruptPublication(t *testing.T, update bool, at string) *crashStore {
	t.Helper()
	a, p := publicationFixture(t, update)
	c := &crashStore{rehearsal: p}
	a.store = c
	p.fault = at
	p.disk["app/.tforge/project.yaml"] = document{Bytes: "seed"}
	if a.apply(a.record(p.dir.now.Current)) != recoveryRequired || c.durable == nil {
		t.Fatal("missed interruption", at)
	}
	return c
}

func TestRecovery(t *testing.T) {
	for n := 31; n <= 40; n++ {
		t.Run(fmt.Sprintf("SF-28-%02d", n), func(t *testing.T) {
			at := map[int]string{31: "prepare", 32: "progress", 33: "replace " + paths[2], 34: "mark", 35: "commit", 36: "retire", 37: "mark", 38: "mark", 39: "mark", 40: "mark"}[n]
			c := interruptPublication(t, n == 39, at)
			want := recovered
			switch n {
			case 37:
				d := c.disk[paths[0]]
				d.Bytes = "later edit"
				c.disk[paths[0]] = d
				want = recoveryRequired
			case 38:
				c.durable.Predecessor.PlanDigest = hash("damaged")
				want = recoveryRequired
			case 39:
				delete(c.private, c.durable.Operation)
				want = recoveryRequired
			case 40:
				a, first := reopen(c)
				first.fault = "restore " + paths[1]
				if a.recoverPending() != recoveryRequired || !slices.Equal(first.undoLog, []string{paths[2]}) || !first.sealRecord.restored[2] {
					t.Fatal("missed restoration interrupt")
				}
				c = first
			}
			before := maps.Clone(c.disk)
			a, next := reopen(c)
			got := a.recoverPending()
			t.Logf("result=%d progress=%d reversed=%v revisions=%d pending=%t", got, len(c.progressLog), next.undoLog, next.revisions, next.pending())
			if got != want || next.writes != 0 {
				t.Fatal("unexpected outcome or republication")
			}
			if want == recoveryRequired {
				if !maps.Equal(before, next.disk) || len(next.undoLog) != 0 || next.durable == nil || next.revisions != 0 || a.apply(a.record(next.dir.now.Current)) != recoveryRequired {
					t.Fatal("ambiguous recovery mutated state")
				}
			} else if n == 35 || n == 36 {
				if !maps.Equal(before, next.disk) || next.revisions != 1 || next.pending() || !c.verified.matches(next.baseline) || a.repeat() != unchanged {
					t.Fatal("completion mismatch")
				}
			} else {
				count := map[int]int{31: 0, 32: 1, 33: 2, 34: 3, 40: 2}[n]
				order := slices.Clone(paths[:count])
				slices.Reverse(order)
				if !slices.Equal(next.undoLog, order) || next.pending() || next.revisions != 0 || next.parents != [2]string{} || !maps.Equal(next.disk, map[string]document{"app/.tforge/project.yaml": {Bytes: "seed"}}) {
					t.Fatal("incorrect restoration")
				}
			}
			again, last := reopen(next)
			if want == recovered {
				want = unchanged
			}
			if again.recoverPending() != want || last.revisions != next.revisions || !maps.Equal(last.disk, next.disk) || len(last.undoLog) != 0 {
				t.Fatal("non-idempotent restart")
			}
		})
	}
}

func TestRecoveryAgain(t *testing.T) {
	for _, fault := range []string{"restore sync", "clear sync", "reload " + paths[2], "commit", "retire"} {
		t.Run(fault, func(t *testing.T) {
			phase := "commit"
			if fault == "restore sync" || fault == "clear sync" {
				phase = "mark"
			}
			a, c := reopen(interruptPublication(t, false, phase))
			c.fault = fault
			if a.recoverPending() != recoveryRequired || !c.pending() {
				t.Fatal("lost intent")
			}
			b, d := reopen(c)
			if b.recoverPending() != recovered || d.pending() || b.recoverPending() != unchanged {
				t.Fatal("recovery did not converge")
			}
			if phase == "mark" {
				if d.revisions != 0 || len(d.disk) != 1 || slices.Contains(d.undoLog, paths[2]) {
					t.Fatal("repeated restoration")
				}
			} else if d.revisions != 1 || d.writes != 0 {
				t.Fatal("repeated publication")
			}
		})
	}
}

func TestRecoveryGuards(t *testing.T) {
	for _, fault := range []string{"identity", "permissions", "root", "revoked", "parent", "progress", "exposed", "lost journal", "missing marker", "missing receipt", "changed receipt", "late edit"} {
		t.Run(fault, func(t *testing.T) {
			phase := "mark"
			if fault == "missing marker" {
				phase = "commit"
			}
			if fault == "missing receipt" || fault == "changed receipt" {
				phase = "retire"
			}
			a, c := reopen(interruptPublication(t, false, phase))
			d := c.disk[paths[0]]
			switch fault {
			case "identity":
				d.State.File = "different"
			case "permissions":
				d.State.Mode = 0640
			case "root":
				c.dir.now.Current.Roots[0].Identity = "changed"
			case "revoked":
				c.dir.now.Granted = false
			case "parent":
				c.parents[0] = "other"
			case "progress":
				c.progressLog[0].Bytes = "different"
			case "exposed":
				c.exposed.Store(true)
			case "lost journal":
				c.durable = nil
			case "missing marker":
				c.verified = nil
			case "missing receipt":
				c.baseline = nil
			case "changed receipt":
				c.baseline.Review.Actor = "other"
			case "late edit":
				c.before = func(step string) {
					if step == "restore "+paths[2] {
						d.Bytes = "external"
						c.disk[paths[0]] = d
					}
				}
			}
			c.disk[paths[0]] = d
			expected := maps.Clone(c.disk)
			if a.recoverPending() != recoveryRequired || !c.pending() || len(c.undoLog) != 0 {
				t.Fatal("unsafe restoration")
			}
			expected[paths[0]] = d
			if !maps.Equal(c.disk, expected) {
				t.Fatal("changed a path")
			}
		})
	}
}

func TestRecoveryOwnedUpdate(t *testing.T) {
	a, c := reopen(interruptPublication(t, true, "progress"))
	old := a.record(c.dir.now.Current)
	c.before = func(step string) {
		if step == "restore "+paths[1] {
			if a.recoverPending() != stale || a.apply(a.record(c.dir.now.Current)) != stale {
				t.Fatal("exclusive writer lost")
			}
		}
	}
	if a.recoverPending() != recovered || a.apply(old) != stale || len(c.undoLog) != 1 {
		t.Fatal("failed to restore update")
	}
	for i, path := range paths {
		if c.disk[path] != c.prior[i] {
			t.Fatal("lost original bytes, mode or identity")
		}
	}
}

func TestRecoveryNonemptyParent(t *testing.T) {
	a, c := reopen(interruptPublication(t, false, "mark"))
	path := ".tforge/profiles/keep"
	c.disk[path] = document{Bytes: "unrelated"}
	parents := c.parents
	if a.recoverPending() != recovered || c.disk[path].Bytes != "unrelated" || c.parents != parents {
		t.Fatal("removed nonempty directory")
	}
}

func TestRecoveryInvalidRecord(t *testing.T) {
	for _, bad := range []string{"order", "digest", "metadata", "phase", "revision", "orphan", "depth"} {
		a, c := reopen(interruptPublication(t, false, "mark"))
		s, ok := c.snapshot()
		if !ok || !s.consistent() {
			t.Fatal("control")
		}
		switch bad {
		case "order":
			s.Journal.Images[1] = s.Journal.Images[0]
		case "digest":
			s.Journal.Images[0].NewDigest = [32]byte{}
		case "metadata":
			s.Planned[1].State.Links = 2
			s.Progress[1] = s.Planned[1]
		case "revision":
			s.Revisions = 2
		case "orphan":
			s.Parents[1] = "orphan"
		case "depth":
			s.Parents[0] = "existing"
		case "phase":
			s.Revisions = 1
			s.Committed = &receipt{}
		}
		if s.consistent() {
			t.Fatal("accepted inconsistent", bad)
		}
		if a.recoverPending() != recovered {
			t.Fatal("aliased snapshot")
		}
	}
}

func TestRecoveryExistingDirectory(t *testing.T) {
	for _, at := range []string{"none", "snapshot", "clear"} {
		t.Run(at, func(t *testing.T) {
			a, p := publicationFixture(t, false)
			p.parents[0] = "dir-1/config"
			p.expectedParents = p.parents
			for i := range paths {
				p.dir.now.Files[i].MissingParents--
				p.dir.now.Files[i].Parent = p.parents[0]
				p.dir.now.Current.Targets[i].Parent = p.parents[0]
			}
			c := &crashStore{rehearsal: p}
			a.store = c
			p.fault = "prepare"
			if a.apply(a.record(p.dir.now.Current)) != recoveryRequired || c.sealRecord.parents[0] == "" {
				t.Fatal("missing reservation")
			}
			b, x := reopen(c)
			x.before = func(step string) {
				if step == at {
					x.sealRecord.parents[0] = ""
				}
			}
			want := recoveryRequired
			if at == "none" {
				want = recovered
			}
			if got := b.recoverPending(); got != want || x.parents != p.parents || x.pending() != (want == recoveryRequired) {
				t.Fatalf("result=%d parents=%v", got, x.parents)
			}
		})
	}
}

func TestRecoveryConflictingEvidence(t *testing.T) {
	for _, tc := range []struct {
		name, phase string
		change      func(*crashStore)
	}{
		{"reservation", "progress", func(c *crashStore) {
			d := c.disk[paths[0]]
			d.State.File = "foreign"
			c.disk[paths[0]] = d
			c.sealRecord.planned[0] = d
		}},
		{"lost progress", "mark", func(c *crashStore) { c.progressLog = nil }},
		{"unexpected advance", "mark", func(c *crashStore) { c.revisions = 2 }},
		{"duplicate advance", "commit", func(c *crashStore) { c.revisions = 2 }},
		{"missing advance", "retire", func(c *crashStore) { c.revisions = 0 }},
		{"late marker loss", "commit", func(c *crashStore) {
			c.before = func(step string) {
				if step == "commit" {
					c.sealRecord.marked = false
				}
			}
		}},
		{"missing first", "mark", func(c *crashStore) { delete(c.disk, paths[0]) }},
		{"missing middle", "mark", func(c *crashStore) { delete(c.disk, paths[1]) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, c := reopen(interruptPublication(t, false, tc.phase))
			tc.change(c)
			disk, parents, revisions := maps.Clone(c.disk), c.parents, c.revisions
			for range 2 {
				if got := a.recoverPending(); got != recoveryRequired || c.durable == nil || !c.pending() || c.revisions != revisions || c.parents != parents || !maps.Equal(c.disk, disk) || len(c.undoLog) != 0 {
					t.Fatalf("result=%d revisions=%d undo=%v", got, c.revisions, c.undoLog)
				}
				a, c = reopen(c)
			}
		})
	}
}

func TestRecoveryResumeOwnedFlush(t *testing.T) {
	a, c := reopen(interruptPublication(t, true, "mark"))
	c.fault = "restore sync"
	if a.recoverPending() != recoveryRequired || !c.sealRecord.unsynced[1] || c.disk[paths[1]] != c.prior[1] || len(c.undoLog) != 1 {
		t.Fatal("expected visible unflushed restoration")
	}
	b, x := reopen(c)
	x.fault = "resume sync"
	if b.recoverPending() != recoveryRequired || x.durable == nil || !x.sealRecord.unsynced[1] || len(x.undoLog) != 0 {
		t.Fatal("lost pending flush or repeated inverse")
	}
	d, y := reopen(x)
	var steps []string
	y.before = func(step string) { steps = append(steps, step) }
	if d.recoverPending() != recovered || y.pending() || len(y.undoLog) != 0 || y.disk[paths[1]] != y.prior[1] {
		t.Fatal("flush retry")
	}
	if sync, clear := slices.Index(steps, "resume sync"), slices.Index(steps, "clear"); sync < 0 || clear <= sync {
		t.Fatal(steps)
	}
}

func TestRecoveryFreshApprovalSameCoordinator(t *testing.T) {
	a, p := publicationFixture(t, false)
	c := &crashStore{rehearsal: p}
	a.store = c
	p.fault = "mark"
	old := a.record(p.dir.now.Current)
	if a.apply(old) != recoveryRequired {
		t.Fatal("expected interruption")
	}
	p.fault = ""
	if a.recoverPending() != recovered || a.apply(old) != stale || c.pending() {
		t.Fatal("failed to retire interrupted operation")
	}
	writes, flushes := c.writes, c.flushes
	if a.apply(a.record(p.dir.now.Current)) != committed || a.repeat() != unchanged || c.revisions != 1 || c.pending() || c.writes-writes != 3 || c.flushes-flushes != 3 {
		t.Fatalf("writes=%d flushes=%d revisions=%d", c.writes, c.flushes, c.revisions)
	}
}

func TestRecoverySubstitutedDirectory(t *testing.T) {
	a, c := reopen(interruptPublication(t, false, "mark"))
	c.before = func(step string) {
		if step == "clear" {
			c.parents[1] = "foreign"
		}
	}
	if a.recoverPending() != recoveryRequired || c.parents[1] != "foreign" || c.durable == nil || !c.pending() {
		t.Fatal("removed substituted parent or lost intent")
	}
}

func TestRecoveryLaggingProgress(t *testing.T) {
	a, c := reopen(interruptPublication(t, false, "progress"))
	if len(c.progressLog) != 0 || c.disk[paths[0]] != c.sealRecord.planned[0] || a.recoverPending() != recovered || len(c.undoLog) != 1 || c.pending() {
		t.Fatal("single unrecorded replacement must be recoverable")
	}
}
