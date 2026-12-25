package transaction

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

func raw(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile("../../docs/bootstrap/m15-shared/" + name + ".json")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func object(t *testing.T, name string) map[string]any {
	t.Helper()
	var v map[string]any
	if err := json.Unmarshal([]byte(raw(t, name)), &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func hash(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func digest(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return hash(string(b))
}

// Construct a reviewed projection from the public synthetic vectors. The
// separate authority below is the only source of a simulated approval.
func reviewed(t *testing.T, variant string) request {
	t.Helper()
	plan := object(t, "review-plan")
	inventory := object(t, "inventory")
	bundle := object(t, "onboarding")["pin"]
	resolution := object(t, "reviewed")
	decision := resolution["decisions"].([]any)[2].(map[string]any)
	switch variant {
	case "remove lock":
		components := inventory["components"].([]any)
		web := components[len(components)-1].(map[string]any)
		sources := web["sources"].([]any)
		if sources[1].(map[string]any)["path"] != "web/package-lock.json" {
			t.Fatal("lock fixture")
		}
		web["sources"] = slices.Delete(sources, 1, 2)
		web["values"] = []string{"pnpm"}
		decision["observed"], decision["conflict"] = web["values"], false
		plan["decisions"].([]any)[1].(map[string]any)["observed"] = web["values"]
	case "policy update":
		policy := digest(map[string]any{"allowed": []string{"npm", "pnpm"}, "version": "2"})
		rules := decision["rules"].([]any)
		refs := []string{policy + "#/allowed", rules[1].(string)}
		slices.Sort(refs)
		decision["rules"] = refs
		resolution["policyDigest"], plan["policyDigest"] = policy, policy
	case "shared":
	default:
		t.Fatal("unknown scenario")
	}
	inputs := digest(map[string]any{"inventory": inventory, "resolution": resolution, "pin": bundle})
	recorded := plan["planDigest"]
	delete(plan, "planDigest")
	plan["inputsDigest"] = inputs
	if variant == "shared" && digest(plan) != recorded {
		t.Fatal("reviewed plan mismatch")
	}
	r := request{binding: binding{
		Actor: "demo-actor", Workspace: "dir-1",
		Name: plan["workspace"].(string), Layout: plan["layout"].(string),
		Grants: "grant-1", Resources: digest(bundle), Revision: "initial",
		PlanDigest: digest(plan), InputsDigest: inputs,
		PolicyDigest: plan["policyDigest"].(string), BaselineDigest: plan["baselineDigest"].(string),
	}}
	for i, id := range plan["repositories"].([]any) {
		r.Roots = append(r.Roots, root{id.(string), fmt.Sprintf("repo-%d", i)})
	}
	for i, c := range plan["changes"].([]any) {
		row := c.(map[string]any)
		body := raw(t, []string{"catalog", "engineering", "configured"}[i])
		if hash(body) != row["after"] || row["before"] != nil {
			t.Fatal("reviewed bytes mismatch")
		}
		r.Targets = append(r.Targets, target{Path: row["path"].(string), Action: row["action"].(string), Parent: "dir-1/absent", After: body})
	}
	return r
}

// Replacing a parent traps an attempted traversal. The conditional
// comparison and simulated entry run under the same directory guard.
type directory struct {
	mu                               sync.Mutex
	now                              observation
	pending, linked, unsupported     bool
	atOpen, atBoundary               func()
	inspected, entries, outsideReads int
	outside                          string
}

func (d *directory) unfinished() bool { return d.pending }

func (d *directory) open() observation {
	if d.linked {
		return observation{}
	}
	return d.now
}

func (d *directory) inspect() observation {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.inspected++
	if d.atOpen != nil {
		d.atOpen()
	}
	return d.open()
}

func (d *directory) conditional(check func(observation) outcome) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.atBoundary != nil {
		d.atBoundary()
	}
	if d.unsupported {
		return false
	}
	if check(d.open()) == admitted {
		d.entries++
		if d.linked {
			d.outsideReads++
			d.outside = "changed"
		}
	}
	return true
}

func setup(t *testing.T) (*authority, *directory, *nonce) {
	t.Helper()
	r := reviewed(t, "shared")
	d := &directory{outside: "preserve", now: observation{Current: r, Protected: true, Contained: true, Owned: true, Conditional: true, Granted: true, Actionable: true}}
	a := &authority{workspace: r.Workspace, guard: d}
	return a, d, a.record(r)
}

func checkRefusal(t *testing.T, a *authority, d *directory, id *nonce, want outcome) {
	t.Helper()
	if got := a.admit(id); got != want {
		t.Fatalf("got %d want %d", got, want)
	}
	if a.admit(id) != stale || d.entries != 0 || d.outsideReads != 0 || d.outside != "preserve" {
		t.Fatal("effect or reusable approval")
	}
}

func TestAdmission(t *testing.T) {
	t.Run("SF-28-01", func(t *testing.T) {
		a, d, id := setup(t)
		d.atBoundary = func() {
			a.mu.Lock()
			defer a.mu.Unlock()
			if _, ok := a.approvals[id]; ok || !a.busy {
				t.Fatal("approval live or no owner")
			}
		}
		if a.admit(id) != admitted || d.entries != 1 || a.busy {
			t.Fatal("writer lifecycle")
		}
	})
	t.Run("SF-28-02", func(t *testing.T) {
		a, d, id := setup(t)
		if a.admit(id) != admitted || a.admit(id) != stale || d.inspected != 1 || d.entries != 1 {
			t.Fatal("replay")
		}
	})
	t.Run("SF-28-03", func(t *testing.T) {
		a, d, id := setup(t)
		d.now.Current.Actor = "other"
		checkRefusal(t, a, d, id, stale)
	})
	t.Run("SF-28-04", func(t *testing.T) {
		a, d, id := setup(t)
		d.now.Current = reviewed(t, "remove lock")
		checkRefusal(t, a, d, id, stale)
	})
	t.Run("SF-28-05", func(t *testing.T) {
		a, d, id := setup(t)
		d.now.Current = reviewed(t, "policy update")
		checkRefusal(t, a, d, id, stale)
	})
	t.Run("SF-28-06", func(t *testing.T) {
		a, d, id := setup(t)
		d.now.Current.Roots[0].Identity = "same-path-new-directory"
		checkRefusal(t, a, d, id, stale)
	})
	t.Run("SF-28-07", func(t *testing.T) {
		a, d, id := setup(t)
		loser := a.record(d.now.Current)
		entered, release, done := make(chan struct{}), make(chan struct{}), make(chan outcome, 1)
		d.atBoundary = func() { close(entered); <-release }
		go func() { done <- a.admit(id) }()
		<-entered
		got := a.admit(loser)
		close(release)
		if <-done != admitted || got != stale || a.admit(loser) != stale || d.entries != 1 || d.inspected != 1 {
			t.Fatal("contended admission")
		}
		d.atBoundary = nil
		fresh := a.record(d.now.Current)
		d.now.Granted = false
		if a.admit(fresh) != stale || d.inspected != 2 || d.entries != 1 {
			t.Fatal("loser skipped revalidation")
		}
	})
	t.Run("SF-28-08", func(t *testing.T) {
		a, d, id := setup(t)
		d.atOpen = func() { d.linked = true }
		checkRefusal(t, a, d, id, unsafe)
	})
	t.Run("SF-28-09", func(t *testing.T) {
		a, d, id := setup(t)
		d.atBoundary = func() { d.linked = true }
		checkRefusal(t, a, d, id, unsafe)
		if !d.linked {
			t.Fatal("fault not injected")
		}
	})
	t.Run("SF-28-10", func(t *testing.T) {
		a, d, id := setup(t)
		d.now.Conditional = false
		checkRefusal(t, a, d, id, unsafe)
		if !d.now.Actionable || !d.now.Current.valid() {
			t.Fatal("preview changed")
		}
	})
}

func TestConcurrentReplay(t *testing.T) {
	a, d, id := setup(t)
	var wg sync.WaitGroup
	var wins atomic.Int32
	start := make(chan struct{})
	for range 32 {
		wg.Go(func() {
			<-start
			if a.admit(id) == admitted {
				wins.Add(1)
			}
		})
	}
	close(start)
	wg.Wait()
	if wins.Load() != 1 || d.entries != 1 || d.inspected != 1 {
		t.Fatal("non-exclusive admission")
	}
}

func TestAdmissionGuards(t *testing.T) {
	for name, alter := range map[string]func(*observation){
		"grant":          func(o *observation) { o.Current.Grants = "other" },
		"bundle":         func(o *observation) { o.Current.Resources = "other" },
		"workspace":      func(o *observation) { o.Current.Workspace = "other" },
		"parent":         func(o *observation) { o.Current.Targets[1].Parent = "other" },
		"bytes":          func(o *observation) { o.Current.Targets[0].After += "\n" },
		"action":         func(o *observation) { o.Current.Targets[0].Action = "update" },
		"target removed": func(o *observation) { o.Current.Targets = o.Current.Targets[:2] },
		"revision":       func(o *observation) { o.Current.Revision = "other" },
		"baseline":       func(o *observation) { o.Current.BaselineDigest = hash("other") },
		"lost readiness": func(o *observation) { o.Actionable = false },
		"root order":     func(o *observation) { slices.Reverse(o.Current.Roots) },
		"grant revoked":  func(o *observation) { o.Granted = false },
	} {
		t.Run(name, func(t *testing.T) {
			a, d, id := setup(t)
			d.atBoundary = func() { alter(&d.now) }
			checkRefusal(t, a, d, id, stale)
		})
	}
	for name, alter := range map[string]func(*directory){
		"no protection": func(d *directory) { d.now.Protected = false },
		"unowned":       func(d *directory) { d.now.Owned = false },
		"no guard":      func(d *directory) { d.unsupported = true },
	} {
		t.Run(name, func(t *testing.T) { a, d, id := setup(t); alter(d); checkRefusal(t, a, d, id, unsafe) })
	}
	t.Run("pending recovery", func(t *testing.T) {
		a, d, id := setup(t)
		d.pending = true
		checkRefusal(t, a, d, id, recoveryRequired)
		if d.inspected != 0 {
			t.Fatal("read before recovery check")
		}
	})
	t.Run("no decision", func(t *testing.T) {
		a, d, _ := setup(t)
		_, _, foreign := setup(t)
		for _, id := range []*nonce{nil, new(nonce), foreign} {
			checkRefusal(t, a, d, id, stale)
		}
		if d.inspected != 0 {
			t.Fatal("unapproved inspection")
		}
	})
}

func TestInvalidRequest(t *testing.T) {
	for name, alter := range map[string]func(*request){
		"alias":        func(r *request) { r.Roots[1].Identity = r.Roots[0].Identity },
		"outside":      func(r *request) { r.Targets[0].Path = "../catalog.yaml" },
		"duplicate":    func(r *request) { r.Targets[1] = r.Targets[0] },
		"unsorted":     func(r *request) { slices.Reverse(r.Targets) },
		"delete":       func(r *request) { r.Targets[0].Action = "delete" },
		"preimage":     func(r *request) { r.Targets[0].Before = "unowned" },
		"missing file": func(r *request) { r.Targets[0].Action = "update" },
		"missing pin":  func(r *request) { r.InputsDigest = "" },
		"invalid pin":  func(r *request) { r.PlanDigest = strings.Repeat("x", 64) },
		"empty":        func(r *request) { r.Targets = nil },
	} {
		t.Run(name, func(t *testing.T) {
			a, d, _ := setup(t)
			alter(&d.now.Current)
			checkRefusal(t, a, d, a.record(d.now.Current), unsafe)
			if d.inspected != 0 {
				t.Fatal("opened invalid scope")
			}
		})
	}
}

func TestOwnedUpdate(t *testing.T) {
	for _, variant := range []string{"unchanged preimage", "edited", "replaced"} {
		t.Run(variant, func(t *testing.T) {
			a, d, _ := setup(t)
			r := &d.now.Current
			current := r.Targets[1]
			current.Action = "update"
			current.Parent = "dir-1/profiles"
			current.File = "file-1"
			current.Before = current.After
			current.After = strings.Replace(current.Before, `"manager": "pnpm"`, `"manager": "npm"`, 1)
			r.Targets = []target{current}
			r.Revision = "rev-1"
			r.BaselineDigest = hash(current.Before)
			r.PlanDigest = hash("synthetic reviewed profile update")
			id := a.record(*r)
			switch variant {
			case "edited":
				r.Targets[0].Before += "\n"
			case "replaced":
				r.Targets[0].File = "file-2"
			default:
				if a.admit(id) != admitted || d.entries != 1 {
					t.Fatal("owned update rejected")
				}
				return
			}
			checkRefusal(t, a, d, id, stale)
		})
	}
}

// Exercise broken adapters separately from the normal directory double.
type faultyGuard struct {
	*directory
	calls int
}

func (f faultyGuard) conditional(check func(observation) outcome) bool {
	for range f.calls {
		if check(f.now) == admitted {
			f.entries++
		}
	}
	return true
}

func TestGuardContract(t *testing.T) {
	for _, n := range []int{0, 2} {
		a, d, id := setup(t)
		a.guard = faultyGuard{d, n}
		if a.admit(id) != unsafe || d.entries > 1 || a.admit(id) != stale {
			t.Fatal("bad callback count")
		}
	}
	a, d, id := setup(t)
	a.guard = nil
	checkRefusal(t, a, d, id, unsafe)
}

func TestRedirectObserverControl(t *testing.T) {
	_, d, _ := setup(t)
	d.linked = true
	// Deliberately ignore the guard in the isolated double to calibrate
	// the outside-target observer, without granting an actual approval.
	d.conditional(func(observation) outcome { return admitted })
	if d.outsideReads != 1 || d.outside != "changed" {
		t.Fatal("missed redirection control")
	}
}

type callbackGuard struct {
	*directory
	run func(func(observation) outcome) bool
}

func (g callbackGuard) conditional(check func(observation) outcome) bool {
	return g.run(check)
}

func TestCallbackLifetime(t *testing.T) {
	for _, mode := range []string{"refused", "skipped", "panic", "success"} {
		t.Run(mode, func(t *testing.T) {
			a, d, id := setup(t)
			var saved func(observation) outcome
			a.guard = callbackGuard{d, func(check func(observation) outcome) bool {
				saved = check
				switch mode {
				case "panic":
					panic("guard failed")
				case "success":
					return d.conditional(check)
				default:
					return mode == "skipped"
				}
			}}
			wantEntries := 0
			if mode == "panic" {
				func() {
					defer func() {
						if recover() != "guard failed" {
							t.Fatal("guard panic lost")
						}
					}()
					a.admit(id)
				}()
			} else {
				want := unsafe
				if mode == "success" {
					want = admitted
					wantEntries = 1
				}
				if got := a.admit(id); got != want {
					t.Fatalf("initial admission %d, want %d", got, want)
				}
			}
			if saved == nil || a.admit(id) != stale || d.entries != wantEntries {
				t.Fatal("invalid initial attempt or replay")
			}
			a.guard = d
			d.atOpen = func() {
				if got := saved(d.now); got != unsafe {
					t.Errorf("expired check returned %d during next admission", got)
				}
			}
			if a.admit(a.record(d.now.Current)) != admitted || d.entries != wantEntries+1 {
				t.Fatal("fresh admission failed")
			}
			if saved(d.now) != unsafe {
				t.Fatal("expired callback revived")
			}
		})
	}
}

func TestConcurrentCallbacks(t *testing.T) {
	a, d, id := setup(t)
	a.guard = callbackGuard{d, func(check func(observation) outcome) bool {
		const callers = 32
		start := make(chan struct{})
		results := make(chan outcome, callers)
		for range callers {
			go func() { <-start; results <- check(d.now) }()
		}
		close(start)
		for range callers {
			switch got := <-results; got {
			case admitted:
				d.entries++
			case unsafe:
			default:
				t.Fatalf("unexpected callback result %d", got)
			}
		}
		return true
	}}
	if a.admit(id) != unsafe || d.entries != 1 || a.admit(id) != stale {
		t.Fatal("duplicate callbacks must invalidate admission and allow at most one positive comparison")
	}
}
