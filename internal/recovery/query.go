// Package recovery compares a recorded decision with one fresh observation.
// The recorded decision never supplies paths or grants.
package recovery

import (
	"errors"
	"regexp"
	"strings"

	"github.com/Thingstead/thingstead-forge/internal/explain"
	"github.com/Thingstead/thingstead-forge/internal/fjord/homebrew"
	"github.com/Thingstead/thingstead-forge/internal/knowledge"
	"github.com/Thingstead/thingstead-forge/internal/workspace"
)

type Result struct {
	SchemaVersion string `json:"schemaVersion"`
	knowledge.Record
	Current      *explain.Result `json:"current"`
	Verification Verification    `json:"verification"`
	Authority    struct {
		GrantsRestored bool `json:"grantsRestored"`
	} `json:"authority"`
}

type Verification struct {
	Status       string `json:"status"`
	Reason       string `json:"reason"`
	Digest       string `json:"digest"`
	Reference    string `json:"reference"`
	Installation string `json:"installation"`
	Publication  string `json:"publication"`
}

var (
	decisionID = regexp.MustCompile(`^D-[0-9]{3,9}$`)
	repoID     = regexp.MustCompile(`^[a-z][a-z0-9-]{0,62}$`)
)

// Query accepts knowledge alone or a caller-asserted source and exactly two
// ID=PATH bindings. Only knowledge errors and usage errors escape the query.
func Query(root, id, source string, bindings []string) (Result, error) {
	return query(root, id, source, bindings, (*explain.Scope).Observe)
}

func query(root, id, source string, bindings []string, observe func(*explain.Scope, string) (explain.Result, string, error)) (Result, error) {
	if len(bindings) == 0 && source == "" {
		record, err := knowledge.Load(root, id)
		if err != nil {
			return Result{}, err
		}
		return history(record, "unbound"), nil
	}
	if root == "" || !decisionID.MatchString(id) || len(bindings) != 2 || !homebrew.ValidSource(source) {
		return Result{}, knowledge.ErrUsage
	}
	roots := make(map[string]string, 2)
	for _, raw := range bindings {
		name, path, ok := strings.Cut(raw, "=")
		if !ok || !repoID.MatchString(name) || path == "" || roots[name] != "" {
			return Result{}, knowledge.ErrUsage
		}
		roots[name] = path
	}
	k, err := workspace.PinKnowledge(root)
	if err != nil {
		return Result{}, knowledge.ErrUnsafe
	}
	defer k.Close()
	record, err := knowledge.Load(root, id)
	if err != nil {
		return Result{}, err
	}
	if !k.Current() {
		return Result{}, knowledge.ErrUnsafe
	}
	e := record.Decision.Spec.Evidence[0]
	if roots[e.Subject] == "" || roots[e.Consumer] == "" || !strings.EqualFold(source, e.Source) {
		return Result{}, knowledge.ErrUsage
	}
	out := history(record, "unreadable")
	scope, err := explain.BindOutside(e.Subject, e.Source, roots, k)
	if err != nil {
		if errors.Is(err, workspace.ErrOverlap) || !k.Current() {
			return Result{}, knowledge.ErrUnsafe
		}
		return out, nil
	}
	defer scope.Close()
	current, digest, err := observe(scope, e.Subject)
	if !k.Current() {
		return Result{}, knowledge.ErrUnsafe
	}
	if err != nil {
		return out, nil
	}
	out.Current = &current
	out.Verification = compare(e, current, digest)
	return out, nil
}

func history(record knowledge.Record, reason string) Result {
	return Result{
		SchemaVersion: "v1alpha1", Record: record,
		Verification: Verification{
			Status: "unavailable", Reason: reason, Digest: "unknown",
			Reference: "unknown", Installation: "unknown", Publication: "unknown",
		},
	}
}

func compare(e knowledge.Evidence, current explain.Result, digest string) Verification {
	v := Verification{
		Status: "stale", Reason: current.Observation, Digest: "changed",
		Reference: "unknown", Installation: "unknown", Publication: "unknown",
	}
	if current.Observation == "missing" {
		v.Digest = "missing"
		return v
	}
	if digest == e.Digest.Value {
		v.Digest = "same"
		v.Reason = "inconsistent_record"
	}
	if current.Observation != "matched" {
		return v
	}
	now := current.Relationships[0].Evidence[0]
	sameRelease := now.Tag == e.Observation.Tag && now.Archive == e.Observation.Archive
	if digest == e.Digest.Value {
		if sameRelease && now.Repository == e.Location.Repository && now.Path == e.Location.Path && now.Line == e.Location.Line && now.Source == e.Source {
			v.Status = "confirmed"
			v.Reason = "identical"
			v.Reference = "confirmed"
		}
		return v
	}
	v.Reason = "content_changed"
	v.Reference = "changed"
	if sameRelease {
		v.Reference = "confirmed"
	}
	return v
}
