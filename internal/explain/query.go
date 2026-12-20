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
var ErrUnavailable = errors.New("explanation unavailable")
var id = regexp.MustCompile(`^[a-z][a-z0-9-]{0,62}$`)

type formulaReader interface {
	ReadFormula(subject string) ([]byte, error)
	Close() error
}

// Scope authorizes one producer and one tap across repeated queries.
type Scope struct {
	subject, source, tap string
	reader               formulaReader
}

// Bind fixes the roles and asserted source for one launch without reading a formula.
// The caller must close the scope when all queries have finished.
func Bind(subject, source string, roots map[string]string) (*Scope, error) {
	return BindOutside(subject, source, roots, nil)
}

// BindOutside additionally excludes the recovery caller's knowledge tree.
// The caller keeps the exclusion pinned until the scope is closed.
func BindOutside(subject, source string, roots map[string]string, exclude *workspace.KnowledgeRoot) (*Scope, error) {
	if len(roots) != 2 || roots[subject] == "" || !homebrew.ValidSource(source) {
		return nil, ErrInvalidQuery
	}
	var tap string
	for name, path := range roots {
		if !id.MatchString(name) || path == "" {
			return nil, ErrInvalidQuery
		}
		if name != subject {
			tap = name
		}
	}
	reader, err := workspace.BindFormulaOutside(roots[subject], roots[tap], exclude)
	if errors.Is(err, workspace.ErrOverlap) {
		return nil, err
	}
	if err != nil {
		return nil, ErrUnavailable
	}
	return &Scope{subject: subject, source: source, tap: tap, reader: reader}, nil
}

func (s *Scope) Close() error { return s.reader.Close() }

// Query checks the requested subject before any filesystem access.
func (s *Scope) Query(subject string) (Result, error) {
	result, _, err := s.Observe(subject)
	return result, err
}

// Observe returns the digest of the exact bytes inspected, even on a
// nonmatch. Keep this extra value out of the public explanation result.
func (s *Scope) Observe(subject string) (Result, string, error) {
	if !id.MatchString(subject) {
		return Result{}, "", ErrInvalidQuery
	}
	if subject != s.subject {
		return Result{}, "", ErrUnavailable
	}
	data, err := s.reader.ReadFormula(s.subject)
	if err != nil {
		return Result{}, "", ErrUnavailable
	}
	tap, source := s.tap, s.source
	result := Result{
		SchemaVersion: "v1alpha1", Subject: subject, Tap: tap, Observation: "missing",
		Relationships: []Relationship{},
		Verification:  Verification{Reference: "unknown", Installation: "unknown", Publication: "unknown"},
	}
	if data == nil {
		return result, "", nil
	}
	digest := fmt.Sprintf("%x", sha256.Sum256(data))
	ref := homebrew.Inspect(data, source)
	result.Observation = ref.Observation
	if ref.Observation == "matched" {
		result.Verification.Reference = "confirmed"
		evidence := Evidence{
			Repository: tap, Path: "Formula/" + subject + ".rb", Line: ref.Line,
			SHA256: digest, Source: source, Tag: ref.Tag, Archive: ref.Archive,
		}
		result.Relationships = []Relationship{{From: tap, To: subject, Kind: "distributes", Evidence: []Evidence{evidence}}}
	}
	return result, digest, nil
}
