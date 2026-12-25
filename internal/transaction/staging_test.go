package transaction

import (
	"crypto/sha256"
	"fmt"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
)

// Synthetic private store. Operation 1 belongs to an unrelated transaction.
type vault struct {
	exposed      atomic.Bool
	fault        string
	history      []string
	spent        map[*nonce]uint64
	allocated    uint64 // durable count, independent of the nonce table
	stagingID    uint64
	stagedImages []image
	private      map[uint64][]image
	durable      *intent
	onPut        func()
	revoke       string
	quarantined  uint64
}

func (v *vault) ready() bool   { return !v.exposed.Load() }
func (v *vault) pending() bool { return v.durable != nil || v.quarantined != 0 }

// Inject loss at the access boundary, before touching protected data.
// The rehearsal serializes operations under a single writer. Quarantine
// is a local interlock, independent of the inaccessible private bytes.
func (v *vault) access(step string) bool {
	if v.revoke == step {
		v.exposed.Store(true)
	}
	return v.ready()
}

func (v *vault) allocationsIntact() bool {
	if uint64(len(v.spent)) != v.allocated {
		return false
	}
	seen := make(map[uint64]bool, len(v.spent))
	for id, op := range v.spent {
		if id == nil || op < 2 || op > v.allocated+1 || seen[op] {
			return false
		}
		seen[op] = true
	}
	return true
}

// Reserve an empty slot before staging. A failed attempt may dispose
// only its own confirmed prefix, even when another slot is damaged.
func (v *vault) ownsStage(op uint64) bool {
	images, exists := v.private[op]
	return exists && op != 0 && v.stagingID == op && v.allocationsIntact() && slices.Equal(images, v.stagedImages)
}

func (v *vault) consume(id *nonce) uint64 {
	if !v.access("consume") {
		return 0
	}
	v.history = append(v.history, "consume")
	if v.fault == "consume" || id == nil || v.spent[id] != 0 || v.stagingID != 0 || !v.allocationsIntact() {
		return 0
	}
	op := v.allocated + 2
	if _, exists := v.private[op]; exists {
		return 0
	}
	v.allocated++
	v.stagingID = op
	v.private[op] = nil
	v.spent[id] = op
	return op
}
func (v *vault) put(op uint64, i image) bool {
	if v.onPut != nil {
		v.onPut()
	}
	if !v.access("put") || !v.ownsStage(op) {
		return false
	}
	step := fmt.Sprintf("put%d", len(v.private[op])+1)
	v.history = append(v.history, step)
	v.private[op] = append(v.private[op], i)
	v.stagedImages = append(v.stagedImages, i)
	return v.fault != step
}
func (v *vault) flush(op uint64) bool {
	if !v.access("flush") || !v.ownsStage(op) {
		return false
	}
	v.history = append(v.history, "flush")
	return len(v.private[op]) > 0 && v.fault != "flush"
}
func (v *vault) seal(j intent) bool {
	if !v.access("seal") || !v.ownsStage(j.Operation) {
		return false
	}
	v.history = append(v.history, "seal")
	if v.fault == "seal" || !slices.Equal(j.Images, v.private[j.Operation]) {
		return false
	}
	v.durable = &j
	v.stagingID, v.stagedImages = 0, nil
	return v.access("ack") && v.fault != "uncertain"
}
func (v *vault) discard(op uint64) bool {
	if v.pending() {
		return false
	}
	if !v.access("discard") || !v.ownsStage(op) {
		v.quarantined = op
		return false
	}
	v.history = append(v.history, "discard")
	delete(v.private, op)
	v.stagingID, v.stagedImages = 0, nil
	return true
}

// No-follow metadata probe precedes content reads, including on the last
// guarded observation. Count reads separately from guarded comparisons.
type stageDirectory struct {
	now   observation
	reads int
	swap  func()
}

func (d *stageDirectory) unfinished() bool { return false }
func (d *stageDirectory) inspect() observation {
	for _, f := range d.now.Files {
		if !f.Absent && (!f.Regular || f.Links != 1 || !f.Owned) || !f.UniqueName {
			return observation{}
		}
	}
	for _, f := range d.now.Files {
		if !f.Absent {
			d.reads++
		}
	}
	return d.now
}
func (d *stageDirectory) conditional(check func(observation) outcome) bool {
	if d.swap != nil {
		d.swap()
	}
	check(d.inspect())
	return true
}

func stagingFixture(t *testing.T, update bool) (*authority, *stageDirectory, *vault) {
	t.Helper()
	r := reviewed(t, "shared")
	if update {
		f := r.Targets[1]
		f.Action, f.Parent, f.File = "update", "dir-1/profiles", "existing"
		f.Before = f.After
		f.After = strings.Replace(f.Before, `"manager": "pnpm"`, `"manager": "npm"`, 1)
		r.Targets = []target{f}
		r.Revision, r.BaselineDigest, r.PlanDigest = "rev-1", hash(f.Before), hash("synthetic reviewed profile update")
	}
	d := &stageDirectory{now: observation{Current: r, Protected: true, Contained: true, Owned: true, Conditional: true, Granted: true, Actionable: true}}
	for _, item := range r.Targets {
		f := fileState{Path: item.Path, Parent: item.Parent, File: item.File, UniqueName: true}
		if update {
			f.Regular, f.Owned, f.Supported, f.Links, f.Mode = true, true, true, 1, 0600
		} else {
			f.Absent = true
			f.MissingParents = strings.Count(f.Path, "/")
		}
		d.now.Files = append(d.now.Files, f)
	}
	v := &vault{spent: map[*nonce]uint64{}, private: map[uint64][]image{1: {{Before: "preserve"}}}}
	return &authority{workspace: r.Workspace, guard: d, store: v}, d, v
}

func stageAttempt(t *testing.T, a *authority, d *stageDirectory, v *vault, want outcome) {
	t.Helper()
	before := d.now.Current.clone()
	files := slices.Clone(d.now.Files)
	id := a.record(before)
	if id == nil {
		t.Fatal("confirmation refused")
	}
	got := a.admit(id)
	if got != want || a.admit(id) != stale {
		t.Fatalf("got %d want %d or replay accepted", got, want)
	}
	if !before.matches(d.now.Current) || !slices.Equal(files, d.now.Files) || !slices.Equal(v.private[1], []image{{Before: "preserve"}}) {
		t.Fatal("source, baseline or unrelated staging changed")
	}
	if want == unsafe && (v.pending() || len(v.private) != 1) {
		t.Fatal("residual private operation")
	}
	if want == staged && (v.spent[id] != 2 || !v.pending() || v.durable.Operation != 2 || v.durable.Predecessor != before.binding || !slices.Equal(v.durable.Roots, before.Roots) || len(v.durable.Images) != len(files)) {
		t.Fatal("incorrect intent binding")
	}
	t.Logf("outcome=%d pending=%t reads=%d steps=%v", got, v.pending(), d.reads, v.history)
}

func TestProtectedStaging(t *testing.T) {
	t.Run("SF-28-11", func(t *testing.T) {
		a, d, v := stagingFixture(t, false)
		loser := a.record(d.now.Current)
		v.onPut = func() {
			if a.admit(loser) != stale {
				t.Fatal("lost exclusivity")
			}
		}
		stageAttempt(t, a, d, v, staged)
		if !slices.Equal(v.history, []string{"consume", "put1", "put2", "put3", "flush", "seal"}) || len(v.durable.Images) != 3 {
			t.Fatal("wrong order")
		}
		for i, item := range v.durable.Images {
			f := d.now.Current.Targets[i]
			if item.State != d.now.Files[i] || !item.State.Absent || item.Before != "" || item.OldDigest != [32]byte{} || item.After != f.After || item.NewDigest != sha256.Sum256([]byte(f.After)) {
				t.Fatal("incorrect creation")
			}
		}
		if a.admit(loser) != stale || a.admit(a.record(d.now.Current)) != recoveryRequired {
			t.Fatal("pending intent bypass")
		}
	})
	t.Run("SF-28-12", func(t *testing.T) {
		a, d, v := stagingFixture(t, true)
		stageAttempt(t, a, d, v, staged)
		got := v.durable.Images[0]
		original := raw(t, "engineering")
		if d.reads != 2 || got.State != d.now.Files[0] || got.Before != original || got.OldDigest != sha256.Sum256([]byte(original)) || got.After != d.now.Current.Targets[0].After || got.NewDigest != sha256.Sum256([]byte(got.After)) {
			t.Fatal("lost preimage or candidate")
		}
	})
	for _, n := range []int{13, 14, 15, 16, 17} {
		t.Run(fmt.Sprintf("SF-28-%02d", n), func(t *testing.T) {
			a, d, v := stagingFixture(t, n == 14 || n == 16)
			switch n {
			case 13:
				f := &d.now.Files[2]
				f.Absent = false
				f.Regular = true
				f.Links = 1
				f.Supported = true
				f.MissingParents = 0
				f.File = "unowned"
			case 14:
				d.now.Files[0].Links = 2
			case 15:
				d.now.Files[0].UniqueName = false
			case 16:
				d.now.Files[0].Regular = false
			case 17:
				d.now.Current.Targets = append(d.now.Current.Targets, target{Path: ".tforge/z-preset.yaml", Action: "create", After: "extra", Parent: "dir-1"})
			}
			stageAttempt(t, a, d, v, unsafe)
			if d.reads != 0 || len(v.history) != 0 {
				t.Fatal("unsafe access")
			}
		})
	}
	t.Run("SF-28-18", func(t *testing.T) {
		a, d, v := stagingFixture(t, true)
		v.exposed.Store(true)
		if a.record(d.now.Current) != nil || len(a.approvals) != 0 || len(v.history) != 0 || d.reads != 0 {
			t.Fatal("unprotected storage used")
		}
	})
	t.Run("SF-28-19", func(t *testing.T) {
		a, d, v := stagingFixture(t, false)
		v.fault = "seal"
		stageAttempt(t, a, d, v, unsafe)
		if !slices.Equal(v.history, []string{"consume", "put1", "put2", "put3", "flush", "seal", "discard"}) {
			t.Fatal(v.history)
		}
	})
	t.Run("SF-28-20", func(t *testing.T) {
		for _, fault := range []string{"put1", "put2", "put3"} {
			a, d, v := stagingFixture(t, false)
			v.fault = fault
			stageAttempt(t, a, d, v, unsafe)
			if v.history[len(v.history)-2] != fault || v.history[len(v.history)-1] != "discard" {
				t.Fatal(v.history)
			}
		}
	})
}

func TestStagingFailures(t *testing.T) {
	for _, fault := range []string{"consume", "flush", "uncertain"} {
		t.Run(fault, func(t *testing.T) {
			a, d, v := stagingFixture(t, true)
			v.fault = fault
			if fault == "uncertain" {
				stageAttempt(t, a, d, v, recoveryRequired)
				if !v.pending() || len(v.private[2]) != 1 || a.admit(a.record(d.now.Current)) != recoveryRequired || len(v.spent) != 1 {
					t.Fatal("ambiguous intent was discarded or overwritten")
				}
				return
			}
			stageAttempt(t, a, d, v, unsafe)
			if slices.Contains(v.history, "seal") || fault == "consume" && len(v.history) != 1 {
				t.Fatal(v.history)
			}
		})
	}
}

func TestStagingRevalidation(t *testing.T) {
	for _, variant := range []string{"protection", "metadata", "format", "late protection", "late link"} {
		t.Run(variant, func(t *testing.T) {
			a, d, v := stagingFixture(t, true)
			id := a.record(d.now.Current)
			want := unsafe
			switch variant {
			case "protection":
				v.exposed.Store(true)
			case "metadata":
				d.swap = func() { d.now.Files[0].Mode = 0640 }
				want = stale
			case "format":
				d.swap = func() { d.now.Files[0].Supported = false }
			case "late protection":
				d.swap = func() { v.exposed.Store(true) }
			case "late link":
				d.swap = func() { d.now.Files[0].Links = 2 }
			}
			if a.admit(id) != want || a.admit(id) != stale || len(v.history) != 0 {
				t.Fatal("staged after changed observation")
			}
			if variant == "late link" && d.reads != 1 {
				t.Fatal("read linked file")
			}
		})
	}
}

func TestIncompleteMetadata(t *testing.T) {
	for _, variant := range []string{"missing", "mismatched", "present", "depth", "permissions", "link", "special", "unowned", "alias"} {
		t.Run(variant, func(t *testing.T) {
			update := variant == "permissions" || variant == "link" || variant == "special" || variant == "unowned"
			a, d, v := stagingFixture(t, update)
			f := &d.now.Files[0]
			switch variant {
			case "missing":
				d.now.Files = nil
			case "mismatched":
				f.Parent = "other"
			case "present":
				f.Absent = false
			case "depth":
				f.MissingParents = 2
			case "permissions":
				f.Mode = 04755
			case "link":
				f.Links = 2
			case "special":
				f.Regular = false
			case "unowned":
				f.Owned = false
			case "alias":
				f.UniqueName = false
			}
			// Supply inconsistent facts even though the adapter claims a safe lookup.
			a.guard = &directory{now: d.now}
			stageAttempt(t, a, d, v, unsafe)
			if len(v.history) != 0 {
				t.Fatal("accepted inconsistent metadata")
			}
		})
	}
}

func TestStagingSharedParents(t *testing.T) {
	for _, tc := range []struct {
		depths [3]int
		want   outcome
	}{
		{[3]int{1, 2, 1}, staged}, {[3]int{0, 1, 0}, staged}, {[3]int{0, 0, 0}, staged},
		{[3]int{1, 2, 0}, unsafe}, {[3]int{1, 1, 1}, unsafe}, {[3]int{0, 2, 0}, unsafe},
	} {
		t.Run(fmt.Sprint(tc.depths), func(t *testing.T) {
			a, d, v := stagingFixture(t, false)
			for i, n := range tc.depths {
				d.now.Files[i].MissingParents = n
			}
			stageAttempt(t, a, d, v, tc.want)
			if tc.want == unsafe && len(v.history) != 0 {
				t.Fatal("inconsistent ancestry reached store")
			}
		})
	}
	for _, tc := range []struct {
		name   string
		depths [3]int
		want   outcome
	}{
		{"late conflict", [3]int{1, 1, 1}, unsafe}, {"coherent drift", [3]int{0, 1, 0}, stale},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, d, v := stagingFixture(t, false)
			d.swap = func() {
				for i, n := range tc.depths {
					d.now.Files[i].MissingParents = n
				}
			}
			id := a.record(d.now.Current)
			if a.admit(id) != tc.want || a.admit(id) != stale || len(v.history) != 0 {
				t.Fatal("late change accepted")
			}
		})
	}
}

func TestStagingProtectionLoss(t *testing.T) {
	for _, tc := range []struct {
		name    string
		copied  int
		history string
	}{
		{"consume", 0, ""},
		{"put1", 0, "consume"},
		{"put2", 1, "consume put1"},
		{"put3", 2, "consume put1 put2"},
		{"flush", 3, "consume put1 put2 put3"},
		{"seal", 3, "consume put1 put2 put3 flush"},
		{"discard", 1, "consume put1"},
		{"ack", 3, "consume put1 put2 put3 flush seal"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, d, v := stagingFixture(t, false)
			v.revoke = tc.name
			if tc.name == "discard" {
				v.fault = "put1"
			}
			if strings.HasPrefix(tc.name, "put") {
				calls := 0
				v.onPut = func() {
					calls++
					if calls == tc.copied+1 {
						v.exposed.Store(true)
					}
				}
			}
			want := recoveryRequired
			if tc.name == "consume" {
				want = unsafe
			}
			stageAttempt(t, a, d, v, want)
			if v.ready() || a.record(d.now.Current) != nil || !slices.Equal(v.history, strings.Fields(tc.history)) || len(v.private[2]) != tc.copied {
				t.Fatal("unprotected access", v.history)
			}
			if tc.name == "consume" {
				if len(v.spent) != 0 {
					t.Fatal("unprotected consumption")
				}
				return
			}
			if tc.name == "ack" {
				if v.durable == nil || v.quarantined != 0 || !slices.Equal(v.durable.Images, v.private[2]) {
					t.Fatal("lost sealed evidence")
				}
			} else if v.durable != nil || v.quarantined != 2 {
				t.Fatal("missing quarantine or unexpected intent")
			}
			saved := slices.Clone(v.private[2])
			v.exposed.Store(false)
			for range 2 {
				if a.admit(a.record(d.now.Current)) != recoveryRequired || len(v.spent) != 1 || !slices.Equal(saved, v.private[2]) || !slices.Equal(v.history, strings.Fields(tc.history)) {
					t.Fatal("overwrote pending evidence")
				}
			}
		})
	}
}
