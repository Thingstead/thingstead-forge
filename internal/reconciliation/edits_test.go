package reconciliation

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func editFixture(t *testing.T) (baseline, snapshots, scan) {
	b, _, s := fixture(t)
	var docs documents
	for i, name := range []string{"catalog", "engineering", "configured"} {
		docs[i].Raw = raw(t, name)
	}
	return b, snapshots{true, true, docs, docs}, s
}

func singleLock(f *fact, manager string) {
	f.Values = []string{manager}
	f.Sources = slices.Clone(f.Sources[:2])
	f.Sources[1].Path = "web/package-lock.json"
	if manager == "pnpm" {
		f.Sources[1].Path = "web/pnpm-lock.yaml"
	}
}

func TestHumanEdits(t *testing.T) {
	for n := 11; n <= 20; n++ {
		t.Run(fmt.Sprintf("SF-29-%02d", n), func(t *testing.T) {
			b, files, s := editFixture(t)
			profile := &files.Current[profileFile].Raw
			web := &s.Facts[3]
			want := review
			var file, choice reason
			switch n {
			case 11:
				singleLock(web, "npm")
				choice = disagreement
			case 12:
				b.Overrides = nil
				*profile = (*profile)[:strings.Index(*profile, `"overrides"`)] + "\"overrides\": []\n  }\n}\n"
				files.Accepted = files.Current
				b.Config.Digests[profileFile] = hash(*profile)
				singleLock(&b.Scan.Facts[3], "npm")
				singleLock(web, "pnpm")
				want = propose
			case 13, 14, 19:
				*profile = strings.Replace(*profile, `"pnpm"`, `"npm"`, 1)
				file, choice = manualEdit, manualEdit
				if n == 14 {
					singleLock(web, "pnpm")
					file, choice = overlap, disagreement
				}
				if n == 19 {
					singleLock(web, "npm")
					file, choice = overlap, adoptChoice
				}
			case 15, 20:
				*profile = strings.Replace(*profile, `"tests": []`, `"tests": ["vitest"]`, 1)
				if n == 15 {
					s.Facts = append(s.Facts, fact{"demo/app", "go", "lib/go.mod", "minimum", observed, []string{"1.26.12"}, []source{{"lib/go.mod", hash("module example.test/lib\n\ngo 1.26.12\n")}}})
					want, file = propose, manualEdit
				} else {
					singleLock(web, "npm")
					file, choice = overlap, disagreement
				}
			case 16:
				*profile = "# retain this comment\r\n" + *profile
				file = formatting
			case 17:
				*profile = strings.Replace(*profile, `"manager":`, `"manager":"npm","manager":`, 1)
				want = blocked
			case 18:
				files.Current[catalogFile] = image{Absent: true}
				file = absentFile
			}
			original := files
			got := compareEdits(&b, files, s)
			if got.Outcome != want || files != original || (got.Preview != "") != (n == 15) {
				t.Fatal("result or preservation", n, got.Outcome)
			}
			if n == 15 && got.Preview != ".tforge/catalog.yaml" {
				t.Fatal("preview scope")
			}
			if n == 12 && (len(got.Evidence.Changes) != 1 || got.Evidence.Changes[0].Override != "" || got.Evidence.Changes[0].Reason != factsChanged) {
				t.Fatal("unexpected override")
			}
			if file == "" {
				if len(got.Files) != 0 {
					t.Fatal("unexpected file")
				}
			} else {
				i := profileFile
				if n == 18 {
					i = catalogFile
				}
				if len(got.Files) != 1 {
					t.Fatal("missing file")
				}
				e := got.Files[0]
				if e.Path != resources[i].path || e.Before != hash(files.Accepted[i].Raw) || e.Reason != file {
					t.Fatal("incorrect preimage")
				}
				if n == 18 {
					if e.After != "" {
						t.Fatal("invented bytes")
					}
				} else if e.After != hash(*profile) {
					t.Fatal("lost human bytes")
				}
				if n == 16 && len(e.Fields) != 0 {
					t.Fatal("invented field")
				}
				if n == 13 && !slices.Equal(e.Fields, []string{"/spec/overrides/0/manager"}) {
					t.Fatal("manager pointer")
				}
			}
			if choice == "" {
				if len(got.Choices) != 0 {
					t.Fatal("invented choice")
				}
			} else {
				if len(got.Choices) != 1 {
					t.Fatal("missing choice")
				}
				c := got.Choices[0]
				slices.SortFunc(web.Sources, compareSource)
				current := "npm"
				if n == 11 || n == 20 {
					current = "pnpm"
				}
				if c.Component != web.id() || c.Previous != "pnpm" || c.Current != current || c.Reason != choice || !reflect.DeepEqual(c.Fresh, web) {
					t.Fatal("wrong three-way comparison")
				}
			}
			slices.Reverse(s.Facts)
			if !reflect.DeepEqual(got, compareEdits(&b, files, s)) {
				t.Fatal("order dependence")
			}
			t.Logf("actor=demo-actor revision=%s outcome=%s files=%d choices=%d", b.Revision, got.Outcome, len(got.Files), len(got.Choices))
		})
	}
}

func TestUnsafeEdits(t *testing.T) {
	b, files, s := editFixture(t)
	if compareEdits(&b, files, s).Outcome != unchanged || compareEdits(nil, files, s).Outcome != review {
		t.Fatal("baseline")
	}
	for _, suffix := range []string{"---\nkind: Profile\n", "---\n", "\xff", "{", "\nextra: 1"} {
		invalid := files
		invalid.Current[profileFile].Raw += suffix
		if compareEdits(&b, invalid, s).Outcome != blocked {
			t.Fatalf("accepted trailing data %q", suffix)
		}
	}
	for _, change := range []func(*snapshots){
		func(f *snapshots) { f.Safe = false },
		func(f *snapshots) { f.Owned = false },
		func(f *snapshots) { f.Accepted[0].Raw += " " },
		func(f *snapshots) { f.Current[0].Absent = true },
		func(f *snapshots) { f.Current[1].Raw = "" },
		func(f *snapshots) { f.Current[2] = f.Current[1] },
	} {
		bad := files
		change(&bad)
		if compareEdits(&b, bad, s).Outcome != blocked {
			t.Fatal("unsafe snapshot")
		}
	}
}

func TestPartialPreviewLimits(t *testing.T) {
	b, files, s := editFixture(t)
	profile := &files.Current[profileFile].Raw
	*profile = strings.Replace(*profile, `"tests": []`, `"tests": ["vitest"]`, 1)
	s.Facts = append(s.Facts, fact{"demo/app", "go", "web/go.mod", "minimum", observed, []string{"1.26.12"}, []source{{"web/go.mod", hash("module example.test/web\n")}}})
	check := func() {
		t.Helper()
		if got := compareEdits(&b, files, s); got.Outcome != review || got.Preview != "" {
			t.Fatal("unsafe partial preview")
		}
	}
	check()
	added := &s.Facts[len(s.Facts)-1]
	added.Path = "new/go.mod"
	added.Sources[0].Path = added.Path
	files.Current[workspaceFile].Raw += "\n"
	check()
	files.Current[workspaceFile] = files.Accepted[workspaceFile]
	*profile = strings.Replace(*profile, "0.1.0", "0.2.0", 1)
	check()
	*profile = files.Accepted[profileFile].Raw + "# keep\n"
	check()
}

func TestYAMLControls(t *testing.T) {
	b, files, s := editFixture(t)
	p := &files.Current[profileFile].Raw
	for _, text := range []string{
		"kind: Profile\napiVersion: factory/v1alpha1\nspec:\n  practices: []\n  practices: []\n",
		"kind: Profile\napiVersion: factory/v1alpha1\nspec: &spec {practices: []}\n",
		strings.Replace(*p, `"manager":`, `"manag\u0065r":"npm","manager":`, 1),
		strings.Replace(*p, `"web"`, `"../web"`, 1),
		strings.Replace(*p, `"tests": []`, `"tests": [1]`, 1),
	} {
		*p = text
		if compareEdits(&b, files, s).Outcome != blocked {
			t.Fatal("unsafe document")
		}
	}
	*p = files.Accepted[profileFile].Raw
	b.Overrides = nil
	if compareEdits(&b, files, s).Outcome != blocked {
		t.Fatal("inconsistent choices")
	}
}
