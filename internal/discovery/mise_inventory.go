package discovery

import (
	"path"

	"github.com/Thingstead/thingstead-forge/internal/discovery/misereader"
	"github.com/Thingstead/thingstead-forge/internal/workspace"
)

type ToolHint struct {
	Source
	Directory, Tool, Value string
}

type MiseInventory struct {
	Complete    bool
	Hints       []ToolHint
	Diagnostics []workspace.Diagnostic
}

// ReadMise preserves independent hints in the order supplied by one
// CollectInputs batch. Directory scope never crosses a repository.
func ReadMise(batch ReaderBatch) MiseInventory {
	result := MiseInventory{Complete: batch.Complete}
	if !batch.Complete {
		return result
	}
	type scope struct{ directory, tool string }
	values := map[scope]string{}
	for _, in := range batch.Inputs {
		name := path.Base(in.Path)
		if name != "mise.toml" && name != ".mise.toml" {
			continue
		}
		note := func(code string) {
			result.Diagnostics = append(result.Diagnostics, workspace.Diagnostic{Path: in.Path, Code: code})
		}
		facts, ok := misereader.Parse(in.Content())
		if !ok {
			result.Complete = false
			note("invalid-or-unsupported-mise")
			continue
		}
		for _, code := range facts.Diagnostics {
			note(code)
		}
		dir := path.Dir(in.Path)
		conflict := false
		for _, hint := range facts.Hints {
			k := scope{dir, hint.Tool}
			if prior, exists := values[k]; exists && prior != hint.Value {
				conflict = true
			}
			values[k] = hint.Value
			result.Hints = append(result.Hints, ToolHint{in.Source, dir, hint.Tool, hint.Value})
		}
		if conflict {
			note("conflicting-hints")
		}
	}
	return result
}
