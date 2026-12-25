package transaction

import (
	"crypto/sha256"
	"fmt"
	"maps"
	"slices"
	"testing"
)

func TestInverse(t *testing.T) {
	for n := 41; n <= 48; n++ {
		t.Run(fmt.Sprintf("SF-28-%02d", n), func(t *testing.T) {
			a, s := inverseFixture(t, n != 42 && n != 47)
			preview, ok := s.preview()
			if !ok || preview.Revision != "accepted-2" {
				t.Fatal("missing current revision")
			}
			for _, x := range preview.Targets {
				i := slices.Index(paths[:], x.Path)
				if x.Before != s.source.Outputs[i].Bytes || x.After != s.prior[i].Bytes || (x.Action == "remove") != (s.prior[i] == (document{})) {
					t.Fatal("incorrect inverse preview")
				}
			}
			var id *nonce
			if n != 45 {
				id = a.record(preview)
			}
			switch n {
			case 43:
				d := s.disk[paths[1]]
				d.Bytes += "later edit"
				s.disk[paths[1]] = d
			case 44:
				s.dir.now.Granted = false
			case 46:
				s.dir.swap = func() { d := s.disk[paths[1]]; d.State.File = "different"; s.disk[paths[1]] = d }
			case 47:
				s.fault = "inverse " + paths[1]
			}
			before := maps.Clone(s.disk)
			parents := s.parents
			got := a.applyInverse(id)
			t.Logf("actor=%s source=%d outcome=%d effects=%d revisions=%d pending=%t before=%s after=%s", preview.Actor, s.source.Operation, got, s.writes, s.revisions, s.pending(), digest(before), digest(s.disk))
			if s.parents != parents {
				t.Fatal("changed directory identities")
			}
			if a.applyInverse(id) != stale {
				t.Fatal("replayed approval")
			}
			switch n {
			case 43, 44, 45, 46:
				if n == 46 {
					d := before[paths[1]]
					d.State.File = "different"
					before[paths[1]] = d
				}
				if got != stale || !maps.Equal(s.disk, before) || s.pending() || s.writes != 0 || s.revisions != 1 || !s.source.matches(s.baseline) {
					t.Fatal("unsafe inverse")
				}
			case 47:
				if got != recoveryRequired || s.writes != 1 || s.durable == nil || s.durable.Operation == s.source.Operation {
					t.Fatal("lost inverse intent")
				}
				b, x := restartInverse(s)
				if b.recoverPending() != recovered || b.recoverPending() != unchanged || !maps.Equal(before, x.disk) || x.revisions != 1 || !x.source.matches(x.baseline) || x.pending() {
					t.Fatal("inverse recovery")
				}
			default:
				if got != committed || s.pending() || s.revisions != 2 || s.baseline.Operation == s.source.Operation || s.writes != len(preview.Targets) || s.parents != s.expectedParents {
					t.Fatal("missing inverse commit")
				}
				for i, path := range paths {
					d, exists := s.disk[path]
					if exists != (s.prior[i] != (document{})) || d.Bytes != s.prior[i].Bytes || d.State.Mode != s.prior[i].State.Mode || d != s.baseline.Outputs[i] {
						t.Fatal("wrong restored output")
					}
					delete(before, path)
				}
				for path, d := range before {
					if s.disk[path] != d {
						t.Fatal("unrelated mutation")
					}
				}
				if n == 48 {
					// Reobserve the accepted inputs without an approval or publication.
					fresh := preview.clone()
					fresh.Revision = fmt.Sprintf("accepted-%d", s.baseline.Operation)
					fresh.BaselineDigest = digest(s.baseline.Outputs)
					s.dir.now.Current = fresh
					if a.repeat() != unchanged || s.writes != 1 || s.revisions != 2 {
						t.Fatal("equal accepted inputs were republished")
					}
					s.dir.now.Current.InputsDigest = hash("drift")
					if a.repeat() != stale {
						t.Fatal("accepted changed inputs")
					}
				}
			}
		})
	}
}

// The protected test adapter takes a snapshot just before forward
// retirement. Retaining a receipt alone never supplies the preimages.
type forwardHistory struct {
	*crashStore
	saved restart
}

func (p *forwardHistory) retire(r receipt) bool {
	h, ok := p.snapshot()
	if !ok || !h.consistent() || !p.crashStore.retire(r) {
		return false
	}
	p.saved = h
	return true
}

type inverseModel struct {
	*rehearsal
	retained restart
	source   receipt
	review   request
	planned  outputs
	// Independent durable reservation, never the writer's live approval.
	reservation intent
	priorSchema [len(paths)]string
	// The protected witness is a separate value copy across reopen.
	inversePhase
	witness inversePhase
}

type inversePhase struct {
	operation        uint64
	visible          outputs
	synced           int
	dirty            bool
	marked, advanced bool
}

func inverseFixture(t *testing.T, update bool) (*authority, *inverseModel) {
	t.Helper()
	a, p := publicationFixture(t, update)
	f := &forwardHistory{crashStore: &crashStore{rehearsal: p}}
	a.store = f
	if a.apply(a.record(p.dir.now.Current)) != committed {
		t.Fatal("forward setup")
	}
	current := p.dir.now.Current.binding
	current.Revision = fmt.Sprintf("accepted-%d", p.baseline.Operation)
	current.PlanDigest = hash("private inverse " + current.Revision)
	current.BaselineDigest = digest(p.baseline.Outputs)
	current.Grants = "fresh-grant"
	plan, ok := inverseOf(f.saved, current)
	if !ok {
		t.Fatal("review")
	}
	s := &inverseModel{rehearsal: p, retained: f.saved, source: p.baseline.clone(), review: plan.clone()}
	for i, key := range []string{"catalog", "engineering", "configured"} {
		if s.prior[i] != (document{}) {
			s.priorSchema[i] = raw(t, key)
		}
	}
	p.dir.now.Current = plan.clone()
	p.dir.now.Files = nil
	for _, x := range plan.Targets {
		p.dir.now.Files = append(p.dir.now.Files, s.source.Outputs[slices.Index(paths[:], x.Path)].State)
	}
	p.progressLog = nil
	p.writes, p.flushes = 0, 0
	p.disk["app/.tforge/project.yaml"] = document{Bytes: "seed"}
	p.disk[".tforge/profiles/keep"] = document{Bytes: "unrelated"}
	a.store = s
	return a, s
}

// During receipt cleanup the observer may already see the committed
// revision. Allow only the exact resulting binding or its predecessor.
// Neither path can renew grants or authorize another publication.
func (s *inverseModel) observedReview() request {
	expected := s.review
	if s.advanced && s.dir.now.Current.binding != expected.binding {
		expected.binding = acceptedInverse(s.result()).Review
	}
	return expected
}

func (s *inverseModel) authorized(b binding, roots []root) bool {
	if s.advanced && b == s.review.binding {
		b = s.observedReview().binding
	}
	return s.rehearsal.authorized(b, roots)
}

func (s *inverseModel) evidence() bool {
	if !s.ready() || !s.allocationsIntact() || s.source.Operation > s.allocated+1 || s.quarantined != 0 || !s.source.matches(s.retained.Committed) ||
		s.prior != s.retained.Prior || !slices.Equal(s.private[s.source.Operation], s.retained.Journal.Images) ||
		!s.authorized(s.review.binding, s.review.Roots) || !s.dir.now.Actionable || !s.dir.now.Current.matches(s.observedReview()) {
		return false
	}
	plan, ok := inverseOf(s.retained, s.review.binding)
	if !ok || !plan.matches(s.review) || s.review.BaselineDigest != digest(s.source.Outputs) ||
		s.review.Revision != fmt.Sprintf("accepted-%d", s.source.Operation) {
		return false
	}
	for i, d := range s.prior {
		if d.Bytes != s.priorSchema[i] {
			return false
		}
	}
	return true
}

func (s *inverseModel) exact(out outputs) bool {
	for i, path := range paths {
		d, exists := s.disk[path]
		if exists != (out[i] != (document{})) || d != out[i] {
			return false
		}
	}
	return true
}

func (s *inverseModel) preview() (request, bool) {
	if !s.ready() || s.pending() || !s.evidence() || s.revisions != 1 || !s.source.matches(s.baseline) || !s.source.matches(s.verified) || !s.exact(s.source.Outputs) {
		return request{}, false
	}
	return s.review.clone(), true
}

func (s *inverseModel) pending() bool {
	return s.vault.pending() || s.reservation.Operation != 0 || s.witness.operation != 0 || s.operation != 0
}

func (s *inverseModel) projection(j intent) (outputs, bool) {
	if j.Operation == 0 || j.Operation == s.source.Operation || j.Predecessor != s.review.binding ||
		!slices.Equal(j.Roots, s.review.Roots) || len(j.Images) != len(s.review.Targets) {
		return outputs{}, false
	}
	next := s.prior
	for k, x := range j.Images {
		t := s.review.Targets[k]
		i := slices.Index(paths[:], t.Path)
		d := s.source.Outputs[i]
		if x.State != d.State || x.Before != d.Bytes || x.OldDigest != d.Digest || x.After != t.After || x.NewDigest != sha256.Sum256([]byte(t.After)) {
			return outputs{}, false
		}
		if t.Action == "restore" {
			next[i].State.File = fmt.Sprintf("restored-%d-%d", j.Operation, i)
		}
	}
	return next, true
}

// A handle observation and the simulated disk must agree. Refresh
// the handle only as part of a guarded effect, never from a later read.
func (s *inverseModel) handlesMatch(out outputs) bool {
	if len(s.dir.now.Files) != len(s.review.Targets) {
		return false
	}
	for k, t := range s.review.Targets {
		i := slices.Index(paths[:], t.Path)
		if i < 0 || s.dir.now.Files[k] != out[i].State {
			return false
		}
	}
	return true
}

func (s *inverseModel) seal(j intent) bool {
	if _, ok := s.preview(); !ok || !s.handlesMatch(s.source.Outputs) {
		return false
	}
	next, ok := s.projection(j)
	if !ok {
		return false
	}
	ok = s.vault.seal(j)
	if s.durable != nil {
		s.reservation = j.clone()
		s.inversePhase = inversePhase{operation: j.Operation, visible: s.source.Outputs}
		s.witness = s.inversePhase
		s.planned = next
		s.verified = nil
		s.progressLog = nil

	}
	return ok
}

func (s *inverseModel) result() receipt {
	return receipt{s.reservation.Operation, s.review.binding, slices.Clone(s.review.Roots), s.planned}
}

// The verified intent names its predecessor. Equal-input comparisons
// after commit instead bind to the new operation and its actual outputs.
func acceptedInverse(r receipt) receipt {
	next := r.clone()
	next.Review.Revision = fmt.Sprintf("accepted-%d", r.Operation)
	next.Review.BaselineDigest = digest(r.Outputs)
	return next
}

func (s *inverseModel) guarded(step string) bool {
	if !s.step(step) || !s.evidence() || !s.intact(s.reservation) ||
		s.inversePhase != s.witness || s.operation != s.reservation.Operation || s.operation != s.allocated+1 ||
		!s.handlesMatch(s.visible) || !s.exact(s.visible) ||
		s.synced != len(s.progressLog) || s.synced > len(s.reservation.Images) {
		return false
	}
	next, ok := s.projection(s.reservation)
	if !ok || next != s.planned {
		return false
	}
	for k, d := range s.progressLog {
		i := slices.Index(paths[:], s.review.Targets[k].Path)
		if d != s.planned[i] {
			return false
		}
	}
	r := s.result()
	if s.marked {
		if !r.matches(s.verified) || s.visible != s.planned || s.synced != len(s.review.Targets) || s.dirty {
			return false
		}
	} else if s.verified != nil {
		return false
	}
	if s.advanced {
		return s.marked && s.revisions == 2 && acceptedInverse(r).matches(s.baseline)
	}
	return s.revisions == 1 && s.source.matches(s.baseline)
}

func (s *inverseModel) snapshot() (restart, bool) {
	if !s.guarded("inverse snapshot") {
		return restart{}, false
	}
	state := restart{Journal: s.reservation.clone(), Prior: s.source.Outputs, Planned: s.planned, Live: s.visible, Progress: slices.Clone(s.progressLog), Verified: copyReceipt(s.verified)}
	if s.advanced {
		state.Committed = copyReceipt(s.baseline)
	}
	return state, true
}

func (s *inverseModel) writeInverse(state restart, i int) bool {
	if !s.guarded("inverse "+paths[i]) || s.marked || s.dirty || state.Live != s.visible || state.Planned != s.planned ||
		s.synced >= len(s.review.Targets) || s.review.Targets[s.synced].Path != paths[i] {
		return false
	}
	if s.planned[i] == (document{}) {
		delete(s.disk, paths[i])
	} else {
		s.disk[paths[i]] = s.planned[i]
	}
	s.writes++
	s.visible[i] = s.planned[i]
	s.dir.now.Files[s.synced] = s.visible[i].State
	s.dirty = true
	s.witness = s.inversePhase
	if !s.guarded("inverse sync") {
		return false
	}
	s.flushes++
	s.dirty = false
	s.witness = s.inversePhase
	if !s.guarded("inverse progress") {
		return false
	}
	s.progressLog = append(s.progressLog, s.planned[i])
	s.synced++
	s.witness = s.inversePhase
	return true
}

func (s *inverseModel) verifyInverse(r receipt) bool {
	return s.guarded("inverse reload") && s.result().matches(&r) && s.visible == s.planned && !s.dirty && s.synced == len(s.review.Targets)
}

func (s *inverseModel) mark(r receipt) bool {
	if !s.guarded("inverse mark") || s.marked || !s.result().matches(&r) || s.visible != s.planned || s.dirty || s.synced != len(s.review.Targets) {
		return false
	}
	s.marked = true
	s.witness = s.inversePhase
	s.verified = copyReceipt(&r)
	return true
}

func (s *inverseModel) commit(r receipt) bool {
	if !s.guarded("inverse commit") || !s.marked || s.advanced || !r.matches(s.verified) {
		return false
	}
	next := acceptedInverse(r)
	s.baseline = &next
	s.revisions++
	s.advanced = true
	s.witness = s.inversePhase
	return true
}

func (s *inverseModel) retire(r receipt) bool {
	if !s.guarded("inverse retire") || !s.advanced || !acceptedInverse(r).matches(s.baseline) {
		return false
	}
	s.schema = s.priorSchema
	s.verified = copyReceipt(s.baseline)
	s.dir.now.Current.binding = s.baseline.Review
	s.durable = nil
	s.reservation = intent{}
	s.inversePhase, s.witness = inversePhase{}, inversePhase{}
	return true
}

// Recovery may shorten the visible prefix. The approved journal and
// publication progress must remain identical to the checked snapshot.
func (s *inverseModel) sameRestart(state restart) bool {
	return !s.marked && state.Live == s.visible && state.Prior == s.source.Outputs &&
		state.Planned == s.planned && s.intact(state.Journal) && slices.Equal(state.Progress, s.progressLog)
}

func (s *inverseModel) restore(state restart, i int) bool {
	if !s.guarded("inverse restore") || !s.sameRestart(state) {
		return false
	}
	s.visible[i] = state.Prior[i]
	s.disk[paths[i]] = state.Prior[i]
	for k, t := range s.review.Targets {
		if t.Path == paths[i] {
			s.dir.now.Files[k] = state.Prior[i].State
		}
	}
	s.dirty = true
	s.witness = s.inversePhase
	return s.syncRestore()
}

func (s *inverseModel) syncRestore() bool {
	if !s.dirty {
		return true
	}
	if !s.guarded("inverse restore sync") {
		return false
	}
	s.dirty = false
	s.witness = s.inversePhase
	return true
}

func (s *inverseModel) clear(state restart) bool {
	if !s.syncRestore() || !s.guarded("inverse clear") || !s.sameRestart(state) || s.visible != s.source.Outputs {
		return false
	}
	delete(s.private, s.reservation.Operation)
	s.reservation = intent{}
	s.inversePhase, s.witness = inversePhase{}, inversePhase{}
	s.durable = nil
	s.progressLog = nil
	s.verified = copyReceipt(&s.source)
	return true
}

func restartInverse(s *inverseModel) (*authority, *inverseModel) {
	a, c := reopen(&crashStore{rehearsal: s.rehearsal})
	x := *s
	x.rehearsal = c.rehearsal
	x.reservation = s.reservation.clone()
	x.review = s.review.clone()
	x.source = s.source.clone()
	x.retained.Journal = s.retained.Journal.clone()
	x.retained.Progress = slices.Clone(s.retained.Progress)
	x.retained.Committed = copyReceipt(s.retained.Committed)
	x.retained.Verified = copyReceipt(s.retained.Verified)
	a.store = &x
	return a, &x
}

func TestInverseInterruptions(t *testing.T) {
	for _, at := range []string{"uncertain", "inverse snapshot", "inverse sync", "inverse progress", "inverse reload", "inverse mark", "inverse commit", "inverse retire"} {
		t.Run(at, func(t *testing.T) {
			a, s := inverseFixture(t, false)
			before := maps.Clone(s.disk)
			s.fault = at
			if a.applyInverse(a.record(s.review)) != recoveryRequired || !s.pending() || a.applyInverse(a.record(s.review)) != recoveryRequired {
				t.Fatal("intent not interlocked")
			}
			b, x := restartInverse(s)
			if b.recoverPending() != recovered || b.recoverPending() != unchanged || x.pending() {
				t.Fatal("restart")
			}
			if at == "inverse commit" || at == "inverse retire" {
				if x.revisions != 2 || !x.exact(outputs{}) || x.baseline.Operation == x.source.Operation {
					t.Fatal("verified deletion")
				}
			} else if !maps.Equal(x.disk, before) || x.revisions != 1 || !x.source.matches(x.baseline) {
				t.Fatal("lost pre-inverse state")
			}
		})
	}
}

func TestInverseGuards(t *testing.T) {
	for _, at := range []string{"expired", "storage", "metadata", "identity", "swap", "staging", "changed approval", "unprotected"} {
		t.Run(at, func(t *testing.T) {
			a, s := inverseFixture(t, true)
			plan, _ := s.preview()
			before := maps.Clone(s.disk)
			switch at {
			case "expired":
				delete(s.private, s.source.Operation)
			case "metadata":
				s.dir.now.Files[0].UniqueName = false
			case "identity":
				s.dir.now.Files[0].File = "other"
			case "swap":
				s.dir.swap = func() { s.dir.now.Granted = false }
			case "staging":
				s.fault = "flush"
			case "changed approval":
				plan.Targets[0].After = "different"
			case "unprotected":
				s.dir.now.Protected = false
			}
			id := a.record(plan)
			if at == "storage" {
				s.exposed.Store(true)
			}
			got := a.applyInverse(id)
			if (got != unsafe && got != stale) || s.writes != 0 || !maps.Equal(before, s.disk) || s.pending() || a.applyInverse(id) != stale {
				t.Fatal(got)
			}
		})
	}
	_, s := inverseFixture(t, true)
	if s.review.valid() {
		t.Fatal("inverse admitted as forward")
	}
	current := s.review.binding
	current.Actor = ""
	if _, ok := inverseOf(s.retained, current); ok {
		t.Fatal("missing actor")
	}
	if _, ok := inverseOf(s.retained, s.source.Review); ok {
		t.Fatal("historical authorization")
	}
}

func TestInversePendingEvidence(t *testing.T) {
	for _, at := range []string{"edit", "permission", "reservation", "restore sync", "late marker"} {
		t.Run(at, func(t *testing.T) {
			a, s := inverseFixture(t, false)
			s.fault = "inverse " + paths[2]
			if at == "late marker" {
				s.fault = "inverse commit"
			}
			if a.applyInverse(a.record(s.review)) != recoveryRequired {
				t.Fatal("interrupt")
			}
			b, x := restartInverse(s)
			switch at {
			case "edit":
				x.disk[paths[0]] = document{Bytes: "edit"}
			case "permission":
				x.before = func(step string) {
					if step == "inverse restore" {
						x.dir.now.Granted = false
					}
				}
			case "reservation":
				x.planned[0] = x.source.Outputs[0]
			case "restore sync":
				x.fault = "inverse restore sync"
			case "late marker":
				x.before = func(step string) {
					if step == "inverse commit" {
						x.marked = false
					}
				}
			}
			before := maps.Clone(x.disk)
			if b.recoverPending() != recoveryRequired || !x.pending() || x.revisions != 1 {
				t.Fatal("missing hold")
			}
			if at == "restore sync" {
				c, y := restartInverse(x)
				if c.recoverPending() != recovered || c.recoverPending() != unchanged || !y.exact(y.source.Outputs) {
					t.Fatal("continued recovery")
				}
			} else if !maps.Equal(x.disk, before) {
				t.Fatal("mutation on conflict")
			}
		})
	}
}

func TestInverseAllocation(t *testing.T) {
	for _, at := range []string{"lost", "occupied", "during put", "discard"} {
		t.Run(at, func(t *testing.T) {
			a, s := inverseFixture(t, true)
			forward := slices.Clone(s.private[s.source.Operation])
			next := s.source.Operation + 1
			unrelated := []image{{Before: "unrelated"}}
			switch at {
			case "lost":
				clear(s.spent)
			case "occupied":
				s.private[next] = unrelated
			case "during put":
				s.onPut = func() { s.private[next] = unrelated }
			case "discard":
				s.fault = "put1"
			}
			got := a.applyInverse(a.record(s.review))
			if (got != unsafe && got != stale && got != recoveryRequired) || s.writes != 0 || !slices.Equal(s.private[s.source.Operation], forward) {
				t.Fatal("retained images changed", got)
			}
			if at == "occupied" || at == "during put" {
				if !slices.Equal(s.private[next], unrelated) {
					t.Fatal("discarded another reservation")
				}
			}
			if at == "during put" && !s.pending() {
				t.Fatal("ambiguous staging was not quarantined")
			}
			if at == "discard" {
				if _, exists := s.private[next]; exists || s.pending() {
					t.Fatal("failed to discard owned staging")
				}
				s.fault = ""
				if a.applyInverse(a.record(s.review)) != committed || s.baseline.Operation <= next {
					t.Fatal("reused discarded operation")
				}
			}
		})
	}
}

func TestInverseHandleLoss(t *testing.T) {
	for _, update := range []bool{false, true} {
		for _, field := range []string{"ownership", "links", "identity"} {
			a, s := inverseFixture(t, update)
			before := maps.Clone(s.disk)
			s.before = func(step string) {
				if step != "inverse "+s.review.Targets[0].Path {
					return
				}
				f := &s.dir.now.Files[0]
				switch field {
				case "ownership":
					f.Owned = false
				case "links":
					f.Links++
				case "identity":
					f.File = "substitute"
				}
			}
			if a.applyInverse(a.record(s.review)) != recoveryRequired || !s.pending() || s.writes != 0 || !maps.Equal(before, s.disk) {
				t.Fatal(update, field)
			}
			b, x := restartInverse(s)
			if b.recoverPending() != recoveryRequired || !x.pending() || !maps.Equal(before, x.disk) {
				t.Fatal("lost handle conflict", field)
			}
		}
	}
}

func TestInverseEvidenceLoss(t *testing.T) {
	for _, at := range []string{"marker", "late progress", "restore handle", "flush", "flush retry"} {
		t.Run(at, func(t *testing.T) {
			a, s := inverseFixture(t, at != "late progress")
			s.fault = "inverse mark"
			if at == "marker" {
				s.fault = "inverse commit"
			}
			if a.applyInverse(a.record(s.review)) != recoveryRequired {
				t.Fatal("publication interruption")
			}
			b, x := restartInverse(s)
			switch at {
			case "marker":
				x.marked = false
				x.verified = nil
			case "late progress":
				x.before = func(step string) {
					if step == "inverse restore" {
						x.progressLog = nil
						x.synced = 0
					}
				}
			case "restore handle":
				x.before = func(step string) {
					if step == "inverse restore" {
						x.dir.now.Files[0].Owned = false
					}
				}
			case "flush", "flush retry":
				x.fault = "inverse restore sync"
				if b.recoverPending() != recoveryRequired || !x.dirty || !x.exact(x.source.Outputs) {
					t.Fatal("expected unflushed restore")
				}
				b, x = restartInverse(x)
				if at == "flush" {
					x.dirty = false
				}
				x.fault = "inverse restore sync"
			}
			before := maps.Clone(x.disk)
			if b.recoverPending() != recoveryRequired || !x.pending() || x.durable == nil || x.revisions != 1 || !maps.Equal(x.disk, before) {
				t.Fatal("failed to hold")
			}
			c, y := restartInverse(x)
			if at == "flush retry" {
				var steps []string
				y.before = func(step string) { steps = append(steps, step) }
				if c.recoverPending() != recovered || c.recoverPending() != unchanged || !maps.Equal(y.disk, before) || y.pending() {
					t.Fatal("failed retry")
				}
				sync, clearAt := slices.Index(steps, "inverse restore sync"), slices.Index(steps, "inverse clear")
				if sync < 0 || clearAt <= sync || slices.Contains(steps, "inverse restore") {
					t.Fatal("wrong recovery order", steps)
				}
				if c.applyInverse(c.record(y.review)) != committed || c.repeat() != unchanged {
					t.Fatal("fresh confirmation failed")
				}
			} else if c.recoverPending() != recoveryRequired || !y.pending() || !maps.Equal(y.disk, before) {
				t.Fatal("lost conflict across reopen")
			}
		})
	}
}

func TestInverseReplan(t *testing.T) {
	for _, at := range []string{"", "inverse commit", "inverse retire"} {
		a, s := inverseFixture(t, true)
		original := s.review.clone()
		s.fault = at
		got := a.applyInverse(a.record(original))
		if at != "" {
			if got != recoveryRequired {
				t.Fatal("missed interruption")
			}
			a, s = restartInverse(s)
			if at == "inverse retire" {
				s.dir.now.Current.binding = s.baseline.Review
			}
			if a.recoverPending() != recovered {
				t.Fatal("failed to finish verified update")
			}
		} else if got != committed {
			t.Fatal(got)
		}
		a, s = restartInverse(s)
		before := maps.Clone(s.disk)
		s.dir.now.Current = original.clone()
		if a.repeat() != stale {
			t.Fatal("accepted predecessor")
		}
		s.dir.now.Current.Revision = fmt.Sprintf("accepted-%d", s.baseline.Operation)
		if a.repeat() != stale {
			t.Fatal("accepted old digest")
		}
		var observed outputs
		for i, path := range paths {
			observed[i] = s.disk[path]
		}
		s.dir.now.Current.BaselineDigest = digest(observed)
		if a.repeat() != unchanged || s.revisions != 2 || s.writes != 0 || !maps.Equal(before, s.disk) {
			t.Fatal("fresh equal replan", at)
		}
		s.dir.now.Current.PolicyDigest = hash("changed")
		if a.repeat() != stale {
			t.Fatal("accepted changed policy")
		}
	}
}

func TestInverseCommittedDrift(t *testing.T) {
	for _, field := range []string{"grant", "inputs", "digest", "revision"} {
		a, s := inverseFixture(t, true)
		s.fault = "inverse retire"
		if a.applyInverse(a.record(s.review)) != recoveryRequired || s.revisions != 2 {
			t.Fatal("missed cleanup interruption")
		}
		b, x := restartInverse(s)
		x.dir.now.Current.binding = x.baseline.Review
		current := &x.dir.now.Current
		switch field {
		case "grant":
			current.Grants = "other"
		case "inputs":
			current.InputsDigest = hash("drift")
		case "digest":
			current.BaselineDigest = x.review.BaselineDigest
		case "revision":
			current.Revision = x.review.Revision
		}
		if b.recoverPending() != recoveryRequired || !x.pending() || x.revisions != 2 {
			t.Fatal(field)
		}
		current.binding = x.baseline.Review
		if b.recoverPending() != recovered || b.recoverPending() != unchanged || x.revisions != 2 || b.repeat() != unchanged {
			t.Fatal("cleanup retry", field)
		}
	}
}

func TestInverseSnapshotProgress(t *testing.T) {
	a, s := inverseFixture(t, false)
	s.fault = "inverse mark"
	if a.applyInverse(a.record(s.review)) != recoveryRequired {
		t.Fatal("missed interruption")
	}
	b, x := restartInverse(s)
	before := maps.Clone(x.disk)
	x.before = func(step string) {
		if step == "inverse restore" {
			x.progressLog = nil
			x.synced = 0
			x.witness.synced = 0
		}
	}
	if b.recoverPending() != recoveryRequired || !maps.Equal(before, x.disk) || !x.pending() {
		t.Fatal("accepted progress different from the snapshot")
	}
}
