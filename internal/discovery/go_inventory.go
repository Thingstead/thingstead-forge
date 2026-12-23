package discovery

import (
	"path"

	"github.com/Thingstead/thingstead-forge/internal/discovery/goreader"
	"github.com/Thingstead/thingstead-forge/internal/workspace"
)

type GoComponent struct {
	Source
	Stack              string
	Minimum, Toolchain string
}

type GoInventory struct {
	Complete         bool
	Components       []GoComponent
	Workspaces, Sums []Source
	Diagnostics      []workspace.Diagnostic
}

// ReadGo projects one ordered, unique batch from CollectInputs. The caller
// keeps batch diagnostics separately. A malformed module does not erase
// sibling observations, but prevents an actionable plan.
func ReadGo(batch ReaderBatch) GoInventory {
	result := GoInventory{Complete: batch.Complete}
	if !batch.Complete {
		return result
	}
	for _, in := range batch.Inputs {
		switch path.Base(in.Path) {
		case "go.sum":
			result.Sums = append(result.Sums, in.Source)
		case "go.work":
			result.Workspaces = append(result.Workspaces, in.Source)
			result.Diagnostics = append(result.Diagnostics, workspace.Diagnostic{Path: in.Path, Code: "workspace-marker-only"})
		case "go.mod":
			facts, ok := goreader.Parse(in.Content())
			if !ok {
				result.Complete = false
				result.Diagnostics = append(result.Diagnostics, workspace.Diagnostic{Path: in.Path, Code: "invalid-or-unsupported-module"})
				continue
			}
			result.Components = append(result.Components, GoComponent{Source: in.Source, Stack: "go", Minimum: facts.Minimum, Toolchain: facts.Toolchain})
			if facts.IgnoredReplace {
				result.Diagnostics = append(result.Diagnostics, workspace.Diagnostic{Path: in.Path, Code: "ignored-replace"})
			}
		}
	}
	return result
}
