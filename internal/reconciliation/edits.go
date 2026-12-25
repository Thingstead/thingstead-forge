package reconciliation

import (
	"cmp"
	"crypto/sha256"
	"fmt"
	"maps"
	"path"
	"reflect"
	"slices"
	"strings"
	"unicode/utf8"

	"go.yaml.in/yaml/v4"
	"go.yaml.in/yaml/v4/plugin/loaderlimits"
)

const (
	catalogFile = iota
	profileFile
	workspaceFile
)

var resources = [...]struct{ path, kind string }{
	{".tforge/catalog.yaml", "Catalog"},
	{".tforge/profiles/engineering.yaml", "Profile"},
	{".tforge/workspace.yaml", "Workspace"},
}

// The coordinator attests to ownership, safe reads and schema validation.
// Absent means a confirmed deletion, never a failed read. Strings retain
// exact bytes, including whitespace, without sharing mutable input buffers.
type image struct {
	Raw    string
	Absent bool
}
type documents [3]image
type snapshots struct {
	Safe, Owned       bool
	Accepted, Current documents
}
type fileEdit struct {
	Path, Before, After string // exact byte digests, empty After only for deletion
	Reason              reason
	Fields              []string // changed JSON pointers
}
type choiceEdit struct {
	Repository, Component, Previous, Current string
	Fresh                                    *fact
	Reason                                   reason
}
type comparison struct {
	Outcome  disposition
	Evidence result
	Files    []fileEdit
	Choices  []choiceEdit
	Preview  string // isolated target only, never write authority
}

const (
	absentFile   reason = "owned-file-absent"
	formatting   reason = "formatting-only"
	manualEdit   reason = "manual-edit"
	overlap      reason = "touched-target"
	disagreement reason = "choice-disagrees"
	adoptChoice  reason = "review-adoption"
)

// Keep syntax validation independent of the semantic decoder. In particular,
// aliases and merge keys must never obscure duplicate fields.
func plain(n *yaml.Node) bool {
	if n.Anchor != "" || n.Style&yaml.TaggedStyle != 0 {
		return false
	}
	switch n.Kind {
	case yaml.MappingNode:
		seen := map[string]bool{}
		for i := 0; i < len(n.Content); i += 2 {
			k := n.Content[i]
			if k.ShortTag() != "!!str" || !plain(k) || seen[k.Value] || !plain(n.Content[i+1]) {
				return false
			}
			seen[k.Value] = true
		}
	case yaml.SequenceNode:
		for _, v := range n.Content {
			if !plain(v) {
				return false
			}
		}
	case yaml.ScalarNode:
		return n.ShortTag() == "!!str" || n.ShortTag() == "!!bool" || n.ShortTag() == "!!int"
	default:
		return false
	}
	return true
}

type object = map[string]any

func document(raw, kind string) object {
	if len(raw) > 1<<20 || !utf8.ValidString(raw) {
		return nil
	}
	var doc yaml.Node
	if yaml.Load([]byte(raw), &doc, yaml.WithPlugin(loaderlimits.New(loaderlimits.DepthValue(32)))) != nil ||
		doc.Kind != yaml.DocumentNode || len(doc.Content) != 1 || !plain(doc.Content[0]) {
		return nil
	}
	var out object
	if doc.Load(&out, yaml.WithUniqueKeys()) != nil || out["kind"] != kind || out["apiVersion"] != "factory/v1alpha1" {
		return nil
	}
	if _, ok := out["spec"].(object); !ok {
		return nil
	}
	return out
}

func digest(raw string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(raw))) }

// Recurse only over matching containers. An inserted or removed list
// member holds the list rather than guessing identities from shifted rows.
func differences(p string, a, b any, fields *[]string) {
	if left, ok := a.(object); ok {
		if right, ok := b.(object); ok {
			keys := slices.Collect(maps.Keys(left))
			for k := range right {
				if _, exists := left[k]; !exists {
					keys = append(keys, k)
				}
			}
			slices.Sort(keys)
			for _, k := range keys {
				token := strings.ReplaceAll(strings.ReplaceAll(k, "~", "~0"), "/", "~1")
				differences(p+"/"+token, left[k], right[k], fields)
			}
			return
		}
	}
	if left, ok := a.([]any); ok {
		if right, ok := b.([]any); ok && len(left) == len(right) {
			for i, v := range left {
				differences(fmt.Sprintf("%s/%d", p, i), v, right[i], fields)
			}
			return
		}
	}
	if !reflect.DeepEqual(a, b) {
		*fields = append(*fields, p)
	}
}

type managerChoice struct{ repository, value string }

func managers(profile object) map[key]managerChoice {
	spec := profile["spec"].(object)
	out := map[key]managerChoice{}
	rows, exists := spec["overrides"]
	if !exists {
		return out
	}
	entries, ok := rows.([]any)
	if !ok {
		return nil
	}
	for _, row := range entries {
		obj, _ := row.(object)
		repo, _ := obj["repository"].(string)
		dir, _ := obj["path"].(string)
		manager, _ := obj["manager"].(string)
		tests, ok := obj["tests"].([]any)
		if !ok || !portable(repo) || (dir != "." && !portable(dir)) || manager == "" {
			return nil
		}
		for _, item := range tests {
			if name, _ := item.(string); name == "" {
				return nil
			}
		}
		f := fact{Repository: repo, Stack: "node", Path: path.Join(dir, "package.json")}
		k := key{f.id(), "manager"}
		if out[k].value != "" {
			return nil
		}
		out[k] = managerChoice{repo, manager}
	}
	return out
}

func compareEdits(b *baseline, files snapshots, fresh scan) comparison {
	invalid := comparison{Outcome: blocked, Evidence: hold(blocked, incomplete)}
	if !files.Safe || !files.Owned {
		return invalid
	}
	if b == nil || b.Revision == "" {
		return comparison{Outcome: review, Evidence: hold(review, adoptionRequired)}
	}
	// A compares observations. Here we compare the preimages ourselves so
	// a deleted file never needs a fabricated digest.
	evidence := classify(b, b.Config, fresh)
	if evidence.Outcome == blocked {
		return comparison{Outcome: blocked, Evidence: evidence}
	}
	out := comparison{Outcome: evidence.Outcome, Evidence: evidence}
	var accepted, current map[key]managerChoice
	var catalog object
	for i, resource := range resources {
		prior, now := files.Accepted[i], files.Current[i]
		if prior.Absent || digest(prior.Raw) != b.Config.Digests[i] {
			return invalid
		}
		before := document(prior.Raw, resource.kind)
		if before == nil {
			return invalid
		}
		if i == catalogFile {
			catalog = before
		}
		if i == profileFile {
			accepted = managers(before)
			if accepted == nil {
				return invalid
			}
			for k, v := range b.Overrides {
				if k.Practice == "manager" && accepted[k].value != v {
					return invalid
				}
			}
			for k, v := range accepted {
				if b.Overrides[k] != v.value {
					return invalid
				}
			}
			current = accepted
		}
		if prior == now {
			continue
		}
		edit := fileEdit{Path: resource.path, Before: b.Config.Digests[i], Reason: absentFile}
		if now.Absent {
			if now.Raw != "" {
				return invalid
			}
			if i == profileFile {
				current = nil
			}
		} else {
			after := document(now.Raw, resource.kind)
			if after == nil {
				return invalid
			}
			if i == profileFile {
				current = managers(after)
				if current == nil {
					return invalid
				}
			}
			edit.After = digest(now.Raw)
			differences("", before, after, &edit.Fields)
			edit.Reason = manualEdit
			if len(edit.Fields) == 0 {
				edit.Reason = formatting
			}
		}
		// Attribute overlap per target even when other files also changed.
		if i == profileFile && !now.Absent && slices.ContainsFunc(evidence.Changes, func(d delta) bool { return d.Practice == "manager" }) {
			edit.Reason = overlap
		}
		out.Files = append(out.Files, edit)
		out.Outcome = review
	}
	if current != nil {
		out.compareChoices(accepted, current, fresh)
	}
	if len(out.Files) == 1 && out.Files[0].Path == resources[profileFile].path && out.isolatedNode(catalog) {
		out.Outcome = propose
		out.Preview = resources[catalogFile].path
	}
	return out
}

func (out *comparison) compareChoices(accepted, current map[key]managerChoice, fresh scan) {
	next, _ := normalize(fresh) // validated by classify
	// Keep profile identity even when a choice or its evidence disappears.
	keys := maps.Clone(accepted)
	maps.Copy(keys, current)
	changed := map[key]reason{}
	for _, d := range out.Evidence.Changes {
		changed[key{d.Component, d.Practice}] = d.Reason
	}
	for k, choice := range keys {
		prev, now := accepted[k].value, current[k].value
		why, drifted := changed[k]
		if prev == now && !drifted {
			continue
		}
		f := next.facts[k]
		// Lost evidence and changed provenance still need review. Only a
		// positive observation excluding a configured choice contradicts it.
		switch {
		case !drifted || now == "":
			why = manualEdit
		case f != nil && f.State == observed:
			if !slices.Contains(f.Values, now) {
				why = disagreement
			} else if prev != now && len(f.Values) == 1 {
				why = adoptChoice
			}
		}
		out.Choices = append(out.Choices, choiceEdit{Repository: choice.repository, Component: k.Component, Previous: prev, Current: now, Fresh: f, Reason: why})
	}
	slices.SortFunc(out.Choices, func(a, b choiceEdit) int {
		return cmp.Or(strings.Compare(a.Repository, b.Repository), strings.Compare(a.Component, b.Component))
	})
}

// Only a separate catalog addition can be previewed alongside local test
// changes. Keep those edits visible for review, even in the partial preview.
func (out comparison) isolatedNode(catalog object) bool {
	if out.Evidence.Outcome != propose || len(out.Evidence.Changes) != 1 || len(out.Choices) != 0 {
		return false
	}
	d := out.Evidence.Changes[0]
	if d.Reason != nodeAdded || d.Fresh == nil || d.Fresh.Stack != "go" || path.Base(d.Path) != "go.mod" || d.Practice != "minimum" || len(out.Files[0].Fields) == 0 {
		return false
	}
	// Do not preview a second component at an occupied location.
	rows, ok := catalog["spec"].(object)["components"].([]any)
	if !ok {
		return false
	}
	for _, item := range rows {
		node, ok := item.(object)
		if !ok || node["id"] == d.Component || (node["repository"] == d.Repository && node["path"] == path.Dir(d.Path)) {
			return false
		}
	}
	for _, field := range out.Files[0].Fields {
		parts := strings.Split(field, "/")
		if len(parts) < 5 || parts[1] != "spec" || parts[2] != "overrides" || parts[4] != "tests" {
			return false
		}
	}
	return true
}
