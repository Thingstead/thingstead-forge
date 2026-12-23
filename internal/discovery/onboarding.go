package discovery

import (
	"cmp"
	"crypto/sha256"
	"fmt"
	"path"
	"slices"

	"github.com/Thingstead/thingstead-forge/internal/workspace"
)

// Source identifies evidence without sharing content or a filesystem handle.
// Only presence markers have an empty digest, even for a zero-byte manifest.
type Source struct{ Repository, Path, Digest string }

// ReaderInput gives a built-in reader immutable bytes for one selected path.
type ReaderInput struct {
	Source
	content string
}

func (in ReaderInput) Content() string { return in.content }

type ReaderBatch struct {
	ID          string
	Complete    bool
	Inputs      []ReaderInput
	Diagnostics []workspace.Diagnostic
}

// CollectInputs finishes the bounded walk before handing data to readers.
// An incomplete batch contains only a diagnostic. Callers must withhold
// the whole plan when any batch is incomplete.
func CollectInputs(scope *workspace.OnboardingScope, limits workspace.Limits) ([]ReaderBatch, error) {
	roots, err := scope.ScanInputs(limits)
	if err != nil {
		return nil, err
	}
	batches := make([]ReaderBatch, 0, len(roots))
	for _, root := range roots {
		batches = append(batches, readerBatch(root))
	}
	return batches, nil
}

func readerBatch(root workspace.Inventory) ReaderBatch {
	b := ReaderBatch{ID: root.ID, Complete: root.Limit == nil}
	if root.Limit != nil {
		b.Diagnostics = []workspace.Diagnostic{*root.Limit}
	}
	for _, f := range root.Files {
		in := ReaderInput{Source: Source{Repository: root.ID, Path: f.Path}}
		if f.Data != nil {
			in.content = string(f.Data)
			in.Digest = fmt.Sprintf("%x", sha256.Sum256(f.Data))
		} else if path.Base(f.Path) == ".tool-versions" {
			b.Diagnostics = append(b.Diagnostics, workspace.Diagnostic{Path: f.Path, Code: "unsupported-hint"})
		}
		b.Inputs = append(b.Inputs, in)
	}
	return b
}

// MergeSources combines built-in readers' provenance without collapsing
// identical content at different locations or mutating the supplied slices.
func MergeSources(groups ...[]Source) []Source {
	all := slices.Concat(groups...)
	slices.SortFunc(all, func(a, b Source) int {
		return cmp.Or(cmp.Compare(a.Repository, b.Repository), cmp.Compare(a.Path, b.Path), cmp.Compare(a.Digest, b.Digest))
	})
	return slices.Compact(all)
}
