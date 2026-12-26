package onboarding

import (
	"encoding/json"

	"github.com/Thingstead/thingstead-forge/internal/catalog"
	"github.com/Thingstead/thingstead-forge/internal/presets"
	"github.com/Thingstead/thingstead-forge/internal/review"
)

// Field order and final LF are significant in the SF-20 candidate byte pins.
type metadata struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}
type candidate struct {
	API      string   `json:"apiVersion"`
	Kind     string   `json:"kind"`
	Metadata metadata `json:"metadata"`
	Spec     any      `json:"spec"`
}
type node struct {
	ID         string `json:"id"`
	Repository string `json:"repository"`
	Stack      string `json:"stack"`
	Path       string `json:"path"`
}
type override struct {
	Repository string   `json:"repository"`
	Path       string   `json:"path"`
	Manager    string   `json:"manager"`
	Tests      []string `json:"tests"`
}
type workspaceSpec struct {
	Mode         string   `json:"mode"`
	Repositories []string `json:"repositories"`
	Profile      string   `json:"profile"`
	Catalog      string   `json:"catalog"`
}

func documents(p *review.Plan, d *review.Details, components []catalog.Component, bundle presets.Preview) error {
	nodes := []node{}
	overrides := []override{}
	byID := map[string]catalog.Component{}
	for _, c := range components {
		nodes = append(nodes, node{c.ID, c.Repository, c.Stack, c.Path})
		byID[c.ID] = c
	}
	for _, m := range p.Decisions {
		if m.Configured != nil {
			c := byID[m.ComponentDigest]
			overrides = append(overrides, override{c.Repository, c.Path, *m.Configured, []string{}})
		}
	}
	meta := metadata{p.Workspace, bundle.Pin.Version}
	for _, f := range []struct {
		path, reason string
		value        candidate
	}{
		{".tforge/catalog.yaml", "catalog", candidate{p.APIVersion, "Catalog", meta, map[string]any{"components": nodes, "relationships": []string{}}}},
		{".tforge/profiles/engineering.yaml", "practices", candidate{p.APIVersion, "Profile", metadata{"engineering", meta.Version}, struct {
			Practices []string   `json:"practices"`
			Overrides []override `json:"overrides"`
		}{[]string{}, overrides}}},
		{".tforge/workspace.yaml", "workspace", candidate{p.APIVersion, "Workspace", meta, workspaceSpec{bundle.Base.Mode, p.Repositories, "engineering", p.Workspace}}},
	} {
		raw, err := json.MarshalIndent(f.value, "", "  ")
		if err != nil {
			return err
		}
		raw = append(raw, '\n')
		if len(raw) > 1<<20 {
			return ErrIncompleteInventory
		}
		after := hashBytes(raw)
		p.Changes = append(p.Changes, review.Change{Path: f.path, Reason: f.reason, Action: "create", After: &after})
		d.Files = append(d.Files, review.Document{Path: f.path, After: string(raw), Owned: true, Cleared: true})
	}
	return nil
}
