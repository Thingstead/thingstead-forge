package reconciliation

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
	"testing"
)

func convergenceFixture(t *testing.T) (rehearsal, localBundle) {
	t.Helper()
	b, f, s, v, upgrade := policyFixture(t)
	return rehearsal{Prior: &b, Files: f, Fresh: s, Context: v, Authority: hash("demo-actor parent local identities grants proof at 100"), Planned: f.Current, EvidenceSupported: true}, upgrade
}

func addDocs(t *testing.T, r *rehearsal) {
	t.Helper()
	addRepository(t, r, "demo/docs", 4, 2)
}

func addRepository(t *testing.T, r *rehearsal, repo string, componentAt, repoAt int) {
	t.Helper()
	r.Fresh.Roots = append(r.Fresh.Roots, root{repo, true, true})
	r.Context.Now[repo] = "new-root"
	mod := fact{repo, "go", "go.mod", "minimum", observed, []string{"1.26.12"}, []source{{"go.mod", hash("module example.test/docs\n\ngo 1.26.12\n")}}}
	r.Fresh.Facts = append(r.Fresh.Facts, mod)
	for _, i := range []int{catalogFile, workspaceFile} {
		doc := document(r.Files.Current[i].Raw, resources[i].kind)
		spec := doc["spec"].(object)
		if i == catalogFile {
			spec["components"] = slices.Insert[[]any, any](spec["components"].([]any), componentAt, object{"id": mod.id(), "repository": repo, "path": ".", "stack": "go"})
		} else {
			spec["repositories"] = slices.Insert[[]any, any](spec["repositories"].([]any), repoAt, repo)
		}
		r.Planned[i].Raw = encoded(t, doc) + "\n"
	}
}

func changeTool(r *rehearsal) {
	for i := range r.Fresh.Facts {
		f := &r.Fresh.Facts[i]
		if f.Stack == "mise" && f.Practice == "go" {
			f.Values = []string{"1.26.13"}
			f.Sources = []source{{f.Path, hash("[tools]\ngo = \"1.26.13\"\n[tasks.canary]\nrun = \"DO_NOT_EXECUTE\"\n")}}
			return
		}
	}
	panic("missing tool fixture")
}

func selectUpgrade(r *rehearsal, up localBundle) {
	r.Context.Trusted = append(r.Context.Trusted, up)
	r.Context.Requested = &up.Pin
	r.Fresh.Bundle = up.Pin.Digest
}

// Simulate the exclusive coordinator and the verified receipt boundary.
// No actual filesystem or worker is available to this test double.
type rehearsalStore struct {
	live              rehearsal
	writes, revisions int
}

func (store *rehearsalStore) decide(shown transition, answer reply) preview {
	r := store.live
	p := r.recheck(shown, answer)
	if p.Assessment.Outcome != propose || (answer != approveFiles && answer != approveEvidence) {
		return p
	}
	receipt := confirmation{p.Binding, "accepted-3", r.Planned, true}
	next, repeated := r.replay(shown, answer, receipt)
	if next == nil {
		return repeated
	}
	store.revisions++
	store.writes += len(p.Targets)
	store.live.Prior = next
	store.live.Files.Current, store.live.Files.Accepted = receipt.Outputs, receipt.Outputs
	store.live.Context.Before = maps.Clone(r.Context.Now)
	store.live.Context.Accepted = p.Assessment.CurrentBundle.Pin
	return repeated
}

func TestConvergence(t *testing.T) {
	for n := 31; n <= 40; n++ {
		t.Run(fmt.Sprintf("SF-29-%02d", n), func(t *testing.T) {
			r, up := convergenceFixture(t)
			switch n {
			case 31, 34, 35:
				addDocs(t, &r)
			case 32, 39:
				selectUpgrade(&r, up)
			default:
				changeTool(&r)
			}
			original := r.Prior
			shown := r.inspect()
			if shown.Assessment.Outcome != propose || shown.Binding.Before == shown.Binding.After {
				t.Fatal("missing preview")
			}
			store := rehearsalStore{live: r}
			got := shown
			want := propose
			writes, revisions := 0, 0
			switch n {
			case 31:
				got = store.decide(transition{}, readOnly)
				if !reflect.DeepEqual(got, shown) || !slices.Equal(got.Targets, []string{resources[0].path, resources[2].path}) {
					t.Fatal("preview parity")
				}
			case 32:
				want = review
				got = store.decide(shown.Binding, deferReview)
				if store.live.Context.Accepted != r.Context.Accepted || !reflect.DeepEqual(shown, store.live.inspect()) {
					t.Fatal("defer changed preview")
				}
			case 33:
				want = blocked
				for i, f := range store.live.Fresh.Facts {
					if f.Stack == "mise" {
						store.live.Fresh.Facts[i].Sources[0].Digest = hash("same tool with a new declaration")
					}
				}
				got = store.decide(shown.Binding, approveEvidence)
				if got.Exit != 6 {
					t.Fatal("stale input")
				}
			case 34:
				want = blocked
				store.live.Files.Current[catalogFile].Raw += "# preserve\n"
				before := store.live.Files.Current
				got = store.decide(shown.Binding, approveFiles)
				if got.Exit != 6 || store.live.Files.Current != before || len(got.Assessment.Changes.Files) != 1 || got.Binding != (transition{}) {
					t.Fatal("lost concurrent edit")
				}
			case 35, 36, 39:
				want = unchanged
				revisions = 1
				action := approveEvidence
				if n == 35 {
					action = approveFiles
					writes = 2
				}
				got = store.decide(shown.Binding, action)
				if store.live.Prior.Revision != "accepted-3" || store.live.Prior.Scan.Bundle != r.Fresh.Bundle || store.live.Files.Current != r.Planned {
					t.Fatal("lost verified state")
				}
				for range 2 {
					again := store.live.inspect()
					if !reflect.DeepEqual(got, again) || len(again.Targets) != 0 || len(again.Assessment.Findings) != 0 || len(again.Assessment.Changes.Evidence.Changes) != 0 {
						t.Fatal("nonempty replay")
					}
				}
				if n == 35 && (len(store.live.Prior.Scan.Roots) != 3 || len(store.live.Prior.Scan.Facts) != len(original.Scan.Facts)+1) {
					t.Fatal("duplicate component")
				}
				if n == 39 && store.live.Context.Accepted != up.Pin {
					t.Fatal("lost preset")
				}
				if store.decide(shown.Binding, action).Exit != 6 {
					t.Fatal("approval replay")
				}
			case 37:
				want = review
				store.live.EvidenceSupported = false
				got = store.decide(shown.Binding, approveEvidence)
				if got.Binding != store.live.inspect().Binding || !got.Binding.EvidencePending || len(got.Targets) != 0 {
					t.Fatal("fabricated file update")
				}
			case 38:
				want = blocked
				store.live.Recovering = true
				got = store.decide(shown.Binding, approveEvidence)
				if got.Exit != 7 || store.live.inspect().Exit != 7 {
					t.Fatal("recovery precedence")
				}
			case 40:
				slices.Reverse(store.live.Fresh.Roots)
				slices.Reverse(store.live.Fresh.Facts)
				got = store.live.inspect()
				if !reflect.DeepEqual(shown, got) {
					t.Fatal("unstable diff")
				}
			}
			if got.Assessment.Outcome != want || store.writes != writes || store.revisions != revisions || revisions == 0 && store.live.Prior != original {
				t.Fatal("outcome or effect", got.Assessment.Outcome, store.writes, store.revisions)
			}
			t.Logf("actor=demo-actor revision=%s outcome=%s writes=%d advances=%d exit=%d", store.live.Prior.Revision, want, writes, revisions, got.Exit)
		})
	}
}

func TestConvergenceGuards(t *testing.T) {
	for _, variant := range []string{"unverified", "reused revision", "receipt", "outputs", "read only", "wrong consent", "wrong authority", "pin", "grant", "extra file", "missing node", "extra node", "before", "after", "reason", "recovery", "held"} {
		t.Run(variant, func(t *testing.T) {
			r, _ := convergenceFixture(t)
			addDocs(t, &r)
			shown := r.inspect().Binding
			answer := approveFiles
			done := confirmation{shown, "accepted-3", r.Planned, true}
			switch variant {
			case "unverified":
				done.Verified = false
			case "reused revision":
				done.Revision = r.Prior.Revision
			case "receipt":
				done.Binding.Before = hash("different")
			case "outputs":
				done.Outputs[1].Raw += "\n"
			case "read only":
				answer = readOnly
			case "wrong consent":
				answer = approveEvidence
			case "wrong authority":
				r.Authority = hash("other actor")
			case "pin":
				r.Fresh.Policy = hash("new policy")
				r.Context.Policy.Digest = r.Fresh.Policy
			case "grant":
				r.Fresh.Roots[0].Authorized = false
			case "extra file":
				r.Planned[1].Raw += "\n"
			case "missing node":
				r.Planned[0] = r.Files.Current[0]
			case "extra node":
				doc := document(r.Planned[catalogFile].Raw, "Catalog")
				spec := doc["spec"].(object)
				rows := spec["components"].([]any)
				spec["components"] = append(rows, rows[0])
				r.Planned[catalogFile].Raw = encoded(t, doc) + "\n"
			case "before":
				shown.Before = hash("changed")
			case "after":
				shown.After = hash("changed")
			case "reason":
				shown.Reasons = hash("changed")
			case "recovery":
				r.Recovering = true
			case "held":
				r.Files.Current[1].Raw += "# human edit\n"
			}
			if next, got := r.replay(shown, answer, done); next != nil || got.Assessment.Outcome != blocked {
				t.Fatal("advanced invalid receipt")
			}
		})
	}
}

func TestEvidenceReceipt(t *testing.T) {
	r, _ := convergenceFixture(t)
	changeTool(&r)
	p := r.inspect()
	if p.Binding.Kind != evidenceDecision || len(p.Targets) != 0 {
		t.Fatal("expected evidence only")
	}
	done := confirmation{p.Binding, "accepted-3", r.Planned, true}
	for _, answer := range []reply{approveFiles, readOnly, deferReview, reply(99)} {
		if next, _ := r.replay(p.Binding, answer, done); next != nil {
			t.Fatal("missing evidence consent")
		}
	}
	r.EvidenceSupported = false
	if next, out := r.replay(p.Binding, approveEvidence, done); next != nil || out.Assessment.Outcome != review {
		t.Fatal("unsupported receipt")
	}
	r.EvidenceSupported = true
	// The coordinator rotates authority after intervening revocation.
	r.Authority = hash("restored support generation 2")
	if next, out := r.replay(p.Binding, approveEvidence, done); next != nil || out.Exit != 6 || len(out.Targets) != 0 {
		t.Fatal("restored stale approval")
	}
	p = r.inspect()
	if next, out := r.replay(p.Binding, approveEvidence, done); next != nil || out.Exit != 6 {
		t.Fatal("restored stale receipt")
	}
	done.Binding = p.Binding
	next, out := r.replay(p.Binding, approveEvidence, done)
	if next == nil || out.Assessment.Outcome != unchanged || next.Config != r.Prior.Config {
		t.Fatal("invalid evidence update")
	}
	next.Scan.Facts[0].Sources[0].Path = "changed"
	clear(next.Overrides)
	if !reflect.DeepEqual(r.inspect(), p) {
		t.Fatal("snapshot alias")
	}
}

func TestPendingEvidenceConsent(t *testing.T) {
	r, _ := convergenceFixture(t)
	changeTool(&r)
	r.EvidenceSupported = false
	pending := r.inspect().Binding
	receipt := confirmation{pending, "accepted-3", r.Planned, true}
	if n, p := r.replay(pending, approveEvidence, receipt); n != nil || p.Assessment.Outcome != review || p.Exit != 0 {
		t.Fatal("unsupported transaction must remain pending")
	}
	r.EvidenceSupported = true
	fresh := r.inspect().Binding
	if n, p := r.replay(pending, approveEvidence, receipt); n != nil || p.Exit != 6 || p.Binding != (transition{}) {
		t.Fatal("reused pending consent")
	}
	if n, p := r.replay(fresh, approveEvidence, receipt); n != nil || p.Exit != 6 {
		t.Fatal("reused pending receipt")
	}
	receipt.Binding = fresh
	if n, p := r.replay(fresh, approveEvidence, receipt); n == nil || p.Assessment.Outcome != unchanged || len(p.Targets) != 0 {
		t.Fatal("fresh evidence consent refused")
	}
}

func TestBlockedRecheck(t *testing.T) {
	for _, mode := range []string{"tool", "upgrade", "grant"} {
		t.Run(mode, func(t *testing.T) {
			r, up := convergenceFixture(t)
			action := approveEvidence
			switch mode {
			case "tool":
				changeTool(&r)
			case "upgrade":
				selectUpgrade(&r, up)
			case "grant":
				addDocs(t, &r)
				action = approveFiles
			}
			shown := r.inspect().Binding
			if shown == (transition{}) {
				t.Fatal("missing initial binding")
			}
			if mode == "grant" {
				r.Fresh.Roots[0].Authorized = false
			} else {
				for i, f := range r.Fresh.Facts {
					if f.Stack == "mise" {
						f.State, f.Values, f.Sources = denied, nil, nil
						r.Fresh.Facts[i] = f
					}
				}
			}
			view := r.inspect()
			if view.Assessment.Outcome != blocked || !reflect.DeepEqual(view, r.recheck(shown, readOnly)) {
				t.Fatal("changed read-only assessment")
			}
			n, p := r.replay(shown, action, confirmation{shown, "accepted-3", r.Planned, true})
			if n != nil || p.Exit != 6 || p.Assessment.Outcome != blocked || !p.Assessment.InvalidatesApproval || len(p.Targets) != 0 || p.Binding != (transition{}) {
				t.Fatal("expected stale refusal", p.Exit)
			}
			r.Recovering = true
			if r.recheck(shown, action).Exit != 7 {
				t.Fatal("lost recovery precedence")
			}
		})
	}
}

func TestAdditionOrder(t *testing.T) {
	for _, tc := range []struct {
		name            string
		component, repo int
		valid           bool
	}{
		{"catalog first", 0, 1, false}, {"workspace last", 1, 2, false}, {"between existing rows", 1, 1, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, _ := convergenceFixture(t)
			addRepository(t, &r, "demo/apk", tc.component, tc.repo)
			slices.Reverse(r.Fresh.Facts)
			r.EvidenceSupported = false
			p := r.inspect()
			n, q := r.replay(p.Binding, approveFiles, confirmation{p.Binding, "accepted-3", r.Planned, true})
			if tc.valid {
				if n == nil || q.Assessment.Outcome != unchanged || len(p.Targets) != 2 {
					t.Fatal("ordered insertion refused")
				}
			} else if n != nil || q.Exit != 6 || p.Binding != (transition{}) || len(p.Targets) != 0 {
				t.Fatal("accepted misplaced addition")
			}
		})
	}
}

func TestManifestOrder(t *testing.T) {
	// api/go.mod sorts before go.mod even though "." sorts before "api".
	for _, at := range []int{1, 2} {
		r, _ := convergenceFixture(t)
		mod := fact{"demo/app", "go", "api/go.mod", "minimum", observed, []string{"1.26.12"}, []source{{"api/go.mod", hash("module example.test/app/api\n\ngo 1.26.12\n")}}}
		r.Fresh.Facts = append(r.Fresh.Facts, mod)
		doc := document(r.Planned[catalogFile].Raw, "Catalog")
		spec := doc["spec"].(object)
		spec["components"] = slices.Insert[[]any, any](spec["components"].([]any), at, object{"id": mod.id(), "repository": mod.Repository, "stack": mod.Stack, "path": "api"})
		r.Planned[catalogFile].Raw = encoded(t, doc) + "\n"
		p := r.inspect()
		next, q := r.replay(p.Binding, approveFiles, confirmation{p.Binding, "accepted-3", r.Planned, true})
		if at == 1 {
			if next == nil || q.Assessment.Outcome != unchanged || len(p.Targets) != 1 {
				t.Fatal("manifest order refused", p.Assessment.Outcome)
			}
		} else if next != nil || p.Exit != 6 || p.Binding != (transition{}) {
			t.Fatal("directory order accepted")
		}
	}
}
