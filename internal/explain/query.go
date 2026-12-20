// Package explain builds transport-independent evidence for one release query.
package explain

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"regexp"

	"github.com/Thingstead/thingstead-forge/internal/fjord/homebrew"
	"github.com/Thingstead/thingstead-forge/internal/workspace"
)

type Result struct {
	SchemaVersion string         `json:"schemaVersion"`
	Subject       string         `json:"subject"`
	Tap           string         `json:"tap"`
	Observation   string         `json:"observation"`
	Relationships []Relationship `json:"relationships"`
	Verification  Verification   `json:"verification"`
}
type Relationship struct {
	From     string     `json:"from"`
	To       string     `json:"to"`
	Kind     string     `json:"kind"`
	Evidence []Evidence `json:"evidence"`
}
type Evidence struct {
	Repository string `json:"repository"`
	Path       string `json:"path"`
	Line       int    `json:"line"`
	SHA256     string `json:"sha256"`
	Source     string `json:"source"`
	Tag        string `json:"tag"`
	Archive    string `json:"archive"`
}
type Verification struct {
	Reference    string `json:"reference"`
	Installation string `json:"installation"`
	Publication  string `json:"publication"`
}

var ErrInvalidQuery = errors.New("invalid repository bindings or source")
var id = regexp.MustCompile(`^[a-z][a-z0-9-]{0,62}$`)

// Query inspects the selected tap. Source is a caller assertion about the
// producer. No repository configuration is read to infer that identity.
func Query(subject, source string, roots map[string]string) (Result, error) {
	if len(roots) != 2 || roots[subject] == "" || !homebrew.ValidSource(source) {
		return Result{}, ErrInvalidQuery
	}
	var tap string
	for name, path := range roots {
		if !id.MatchString(name) || path == "" {
			return Result{}, ErrInvalidQuery
		}
		if name != subject {
			tap = name
		}
	}
	data, err := workspace.ReadFormula(roots[subject], roots[tap], subject)
	if err != nil {
		return Result{}, err
	}
	result := Result{
		SchemaVersion: "v1alpha1", Subject: subject, Tap: tap, Observation: "missing",
		Relationships: []Relationship{},
		Verification:  Verification{Reference: "unknown", Installation: "unknown", Publication: "unknown"},
	}
	if data == nil {
		return result, nil
	}
	ref := homebrew.Inspect(data, source)
	result.Observation = ref.Observation
	if ref.Observation == "matched" {
		result.Verification.Reference = "confirmed"
		evidence := Evidence{
			Repository: tap, Path: "Formula/" + subject + ".rb", Line: ref.Line,
			SHA256: fmt.Sprintf("%x", sha256.Sum256(data)), Source: source, Tag: ref.Tag, Archive: ref.Archive,
		}
		result.Relationships = []Relationship{{From: tap, To: subject, Kind: "distributes", Evidence: []Evidence{evidence}}}
	}
	return result, nil
}
