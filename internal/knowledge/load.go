// Package knowledge reads historical decisions as data. A recorded status
// conveys no authority to access repositories or execute work.
package knowledge

import (
	"errors"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Thingstead/thingstead-forge/internal/fjord/homebrew"
	"github.com/Thingstead/thingstead-forge/internal/workspace"
)

var (
	ErrUsage   = errors.New("invalid knowledge arguments")
	ErrInvalid = errors.New("Invalid decision.")
	ErrUnsafe  = errors.New("Cannot safely read knowledge.")

	decisionID  = regexp.MustCompile(`^D-[0-9]{3,9}$`)
	componentID = regexp.MustCompile(`^[a-z][a-z0-9-]{0,62}$`)
	digest      = regexp.MustCompile(`^[0-9a-f]{64}$`)
	tag         = regexp.MustCompile(`^[a-zA-Z0-9_.-]+$`)
	archive     = regexp.MustCompile(`^[a-zA-Z0-9_.-]+\.(zip|tar\.gz)$`)
)

type Record struct {
	Decision  Decision `json:"decision"`
	Rationale string   `json:"rationale"`
}

type Decision struct {
	APIVersion string `json:"apiVersion" yaml:"apiVersion"`
	Kind       string `json:"kind"`
	Metadata   struct {
		Name    string `json:"name"`
		Title   string `json:"title"`
		Version int32  `json:"version"`
	} `json:"metadata"`
	Spec struct {
		Status string `json:"status"`
		Scope  struct {
			Product string `json:"product"`
		} `json:"scope"`
		Rationale string     `json:"rationale"`
		Evidence  []Evidence `json:"evidence"`
	} `json:"spec"`
}

type Evidence struct {
	Kind     string `json:"kind"`
	Subject  string `json:"subject"`
	Consumer string `json:"consumer"`
	Source   string `json:"source"`
	Location struct {
		Repository string `json:"repository"`
		Path       string `json:"path"`
		Line       int    `json:"line"`
	} `json:"location"`
	Digest struct {
		Algorithm string `json:"algorithm"`
		Value     string `json:"value"`
	} `json:"digest"`
	Observation struct {
		Tag     string `json:"tag"`
		Archive string `json:"archive"`
	} `json:"observation"`
}

// Load reads only the selected pair of files. Never expose filesystem or
// parser errors, which can include absolute paths and source fragments.
func Load(root, id string) (Record, error) {
	if root == "" || !decisionID.MatchString(id) {
		return Record{}, ErrUsage
	}
	data, prose, err := workspace.ReadDecision(root, id)
	if errors.Is(err, workspace.ErrInvalidRecord) {
		return Record{}, ErrInvalid
	}
	if err != nil {
		return Record{}, ErrUnsafe
	}
	rationale := string(prose)
	if !safeText(rationale, true) {
		return Record{}, ErrInvalid
	}
	var d Decision
	if !decode(data, &d) || !d.valid(id) {
		return Record{}, ErrInvalid
	}
	return Record{d, rationale}, nil
}

func safeText(s string, multiline bool) bool {
	if !utf8.ValidString(s) || strings.HasPrefix(s, "\ufeff") || strings.TrimSpace(s) == "" {
		return false
	}
	for _, r := range s {
		if multiline && (r == '\n' || r == '\t') {
			continue
		}
		if unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) || r == '\u2028' || r == '\u2029' {
			return false
		}
	}
	return true
}

// Every schema field is required. No valid field admits its Go zero value.
func (d *Decision) valid(id string) bool {
	m, s := d.Metadata, d.Spec
	if d.APIVersion != "factory/v1alpha1" || d.Kind != "Decision" || m.Name != id || m.Version <= 0 ||
		!safeText(m.Title, false) || utf8.RuneCountInString(m.Title) > 160 ||
		!componentID.MatchString(s.Scope.Product) || s.Rationale != "rationale.md" || len(s.Evidence) != 1 {
		return false
	}
	switch s.Status {
	case "accepted", "proposed", "superseded":
	default:
		return false
	}
	e := s.Evidence[0]
	t := e.Observation.Tag
	return e.Kind == "homebrew-release-reference" &&
		componentID.MatchString(e.Subject) && componentID.MatchString(e.Consumer) && e.Subject != e.Consumer &&
		homebrew.ValidSource(e.Source) && e.Location.Repository == e.Consumer &&
		e.Location.Path == "Formula/"+e.Subject+".rb" && e.Location.Line >= 1 && e.Location.Line <= 65536 &&
		e.Digest.Algorithm == "sha256" && digest.MatchString(e.Digest.Value) &&
		t != "." && t != ".." && tag.MatchString(t) && archive.MatchString(e.Observation.Archive)
}
