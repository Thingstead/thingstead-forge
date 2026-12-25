package reconciliation

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestManagerEvidence(t *testing.T) {
	for _, variant := range []string{"narrow", "digest", "missing", "ambiguous", "conflict"} {
		t.Run(variant, func(t *testing.T) {
			b, files, s := editFixture(t)
			prior, web := &b.Scan.Facts[3], &s.Facts[3]
			want := evidenceLost
			switch variant {
			case "narrow":
				singleLock(web, "pnpm")
			case "digest", "ambiguous":
				if variant == "digest" {
					singleLock(prior, "pnpm")
					singleLock(web, "pnpm")
				}
				web.Sources[0].Digest = hash("changed manifest")
				want = factsChanged
			case "missing":
				web.Values = nil
				web.State = missing
				web.Sources = web.Sources[:1]
			case "conflict":
				singleLock(web, "npm")
				want = disagreement
			}
			got := compareEdits(&b, files, s)
			if got.Outcome != review || got.Preview != "" || len(got.Choices) != 1 || got.Choices[0].Current != "pnpm" || got.Choices[0].Reason != want {
				t.Fatalf("expected retained choice with %s, got %v", want, got.Choices)
			}
			if variant == "narrow" && got.Evidence.Changes[0].Reason != evidenceLost {
				t.Fatal("lost marker hidden")
			}
		})
	}
}

func TestOverlapWithOtherEdits(t *testing.T) {
	b, files, s := editFixture(t)
	singleLock(&s.Facts[3], "npm")
	files.Current[profileFile].Raw = strings.Replace(files.Accepted[profileFile].Raw, `"tests": []`, `"tests": ["jest"]`, 1)
	files.Current[workspaceFile].Raw += "# workspace\n"
	for _, catalog := range []bool{false, true} {
		if catalog {
			files.Current[catalogFile].Raw += "# catalog\n"
		}
		got := compareEdits(&b, files, s)
		first := profileFile
		if catalog {
			first = catalogFile
		}
		if got.Outcome != review || got.Preview != "" || len(got.Files) != len(resources)-first {
			t.Fatal("unsafe preview or missing file")
		}
		for i, e := range got.Files {
			target := first + i
			want := formatting
			if target == profileFile {
				want = overlap
			}
			if e.Path != resources[target].path || e.Reason != want || e.After != hash(files.Current[target].Raw) {
				t.Errorf("expected %s with reason %s and current digest", resources[target].path, want)
			}
		}
	}
	files.Current[profileFile] = image{Absent: true}
	if compareEdits(&b, files, s).Files[1].Reason != absentFile {
		t.Fatal("deletion hidden")
	}
}

func TestChoiceOrder(t *testing.T) {
	b, files, s := editFixture(t)
	api := s.Facts[3]
	api.Repository = "demo/api"
	if api.id() <= s.Facts[3].id() {
		t.Fatal("fixture must reverse digest order")
	}
	b.Scan.Facts = append(b.Scan.Facts, api)
	b.Overrides[key{api.id(), "manager"}] = "pnpm"
	profile := strings.Replace(files.Accepted[profileFile].Raw, `"overrides": [`, `"overrides": [
 {"repository":"demo/api","path":"web","manager":"pnpm","tests":[]},`, 1)
	files.Accepted[profileFile].Raw = profile
	b.Config.Digests[profileFile] = hash(profile)
	files.Current[profileFile].Raw = strings.ReplaceAll(profile, "pnpm", "npm")
	for _, present := range []bool{false, true} {
		if present {
			s.Facts = append(s.Facts, api)
		}
		got := compareEdits(&b, files, s)
		if got.Outcome != review || len(got.Choices) != 2 || got.Choices[0].Repository != "demo/api" || got.Choices[0].Component != api.id() || (got.Choices[0].Fresh != nil) != present {
			t.Fatal("expected demo/api before demo/app even without fresh evidence")
		}
		slices.Reverse(s.Facts)
		if !reflect.DeepEqual(got, compareEdits(&b, files, s)) {
			t.Fatal("scan order changed review")
		}
	}
}

func TestProfileSyntaxCompatibility(t *testing.T) {
	b, files, s := editFixture(t)
	original := files.Accepted[profileFile].Raw
	limit := original + "#" + strings.Repeat("x", 1<<20-len(original)-1)
	for _, raw := range []string{limit, strings.TrimSuffix(original, "\n"), strings.ReplaceAll(original, "\n", "\r\n"), strings.Replace(original, `"pnpm"`, `! "pnpm"`, 1)} {
		files.Current[profileFile].Raw = raw
		got := compareEdits(&b, files, s)
		if got.Outcome != review || len(got.Files) != 1 || got.Files[0].Reason != formatting || got.Files[0].After != hash(raw) || files.Current[profileFile].Raw != raw {
			t.Fatal("lost distinct preimage")
		}
	}
	for _, raw := range []string{limit + "x", strings.Replace(original, `"pnpm"`, `!!str "pnpm"`, 1)} {
		files.Current[profileFile].Raw = raw
		if got := compareEdits(&b, files, s); got.Outcome != blocked || got.Preview != "" {
			t.Fatal("unsupported input")
		}
	}
	// Exercise the loader alone. The root collection is at depth zero.
	for _, depth := range []int{32, 33} {
		raw := "kind: Profile\napiVersion: factory/v1alpha1\nspec: {x: " + strings.Repeat("[", depth-1) + "x" + strings.Repeat("]", depth-1) + "}"
		if (document(raw, "Profile") != nil) != (depth == 32) {
			t.Fatal("unexpected collection depth limit")
		}
	}
}

func TestChoiceCompatibility(t *testing.T) {
	b, files, s := editFixture(t)
	// An edit to a supported choice cannot resolve multiple observations.
	files.Current[profileFile].Raw = strings.Replace(files.Accepted[profileFile].Raw, `"pnpm"`, `"npm"`, 1)
	s.Facts[3].Sources[0].Digest = hash("updated package with both locks")
	got := compareEdits(&b, files, s)
	if got.Outcome != review || len(got.Choices) != 1 || got.Choices[0].Reason != factsChanged {
		t.Fatal("ambiguous evidence must stay pending")
	}

	// A replacement row with no fresh observations preserves both identities.
	files.Current[profileFile].Raw = strings.Replace(files.Current[profileFile].Raw, "demo/app", "demo/api", 1)
	s.Facts = slices.Delete(s.Facts, 3, 4)
	got = compareEdits(&b, files, s)
	if got.Outcome != review || len(got.Choices) != 2 {
		t.Fatal("lost add or removal")
	}
	add, remove := got.Choices[0], got.Choices[1]
	if add.Repository != "demo/api" || add.Previous != "" || add.Current != "npm" || remove.Repository != "demo/app" || remove.Previous != "pnpm" || remove.Current != "" {
		t.Fatal("choice transferred")
	}
	for _, c := range got.Choices {
		if c.Fresh != nil || c.Reason != manualEdit {
			t.Fatal("invented evidence or conflict")
		}
	}
}
