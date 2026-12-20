package approval

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/url"
	"regexp"
	"slices"
	"strings"
)

// Evidence is the object service's readback, including the original bytes.
// Readback means the service confirmed durable storage of the entire set.
type Evidence struct {
	Files                      map[string][]byte
	Freeze, Observation, Notes []byte
	Readback                   bool
}

type Pin struct {
	Bytes  int64
	SHA256 string
}

func pin(data []byte) Pin {
	sum := sha256.Sum256(data)
	return Pin{int64(len(data)), hex.EncodeToString(sum[:])}
}

// Verification is the protected verifier's independent assessment, never
// candidate metadata. It owns strict parsing, provenance and cross-checks
// between the freeze, accepted report, manifest and contents. The store
// rechecks the exact bytes against these pins at each boundary.
type Verification struct {
	Scope                                     Scope
	RepositoryName, Commit, Tag               string
	Targets                                   []string
	Files                                     map[string]Pin
	Freeze, Observation, Notes                Pin
	Accepted, Cleanup, GatesPassed, Simulated bool
	ExpiresAt                                 int64
}

var (
	fullCommit = regexp.MustCompile("^[0-9a-f]{40}$")
	previewTag = regexp.MustCompile(`^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)-alpha\.[1-9][0-9]*$`)
)

func (v Verification) paths() []string {
	base := "assets/thingstead-forge_" + strings.TrimPrefix(v.Tag, "v") + "_"
	paths := []string{
		"assets/SHA256SUMS", "assets/release-manifest.json",
		base + "linux_amd64.tar.gz", base + "source.tar.gz", base + "source-offline.tar.gz",
		"linux_amd64-build.json", "linux_amd64-qualification.json", "recipe.json",
	}
	slices.Sort(paths)
	return paths
}

func (v Verification) verify(s Snapshot, e Evidence) Receipt {
	b := s.Bindings[0]
	invalid := Receipt{Status: "reject", Reason: "invalid_evidence"}
	if !v.Accepted || !v.Cleanup || !v.GatesPassed || v.Simulated || s.Now >= v.ExpiresAt ||
		v.Scope != s.Scope || v.RepositoryName != "Thingstead/thingstead-forge" ||
		!fullCommit.MatchString(v.Commit) || !fullCommit.MatchString(b.VerifierRevision) ||
		!fullCommit.MatchString(b.PublisherRevision) || !previewTag.MatchString(v.Tag) ||
		!slices.Equal(v.Targets, []string{"linux/amd64"}) {
		return invalid
	}
	paths := v.paths()
	if len(v.Files) != len(paths) || len(e.Files) > len(paths) {
		return invalid
	}
	for path := range e.Files {
		if _, ok := v.Files[path]; !ok {
			return invalid
		}
	}
	unavailable := Receipt{Status: "hold", Reason: "readback_unavailable"}
	if !e.Readback {
		return unavailable
	}
	check := func(data []byte, p Pin) Receipt {
		if p.Bytes <= 0 {
			return invalid
		}
		if data == nil {
			return unavailable
		}
		if pin(data) != p {
			return invalid
		}
		return Receipt{}
	}
	for _, path := range paths {
		if fail := check(e.Files[path], v.Files[path]); fail.Status != "" {
			return fail
		}
	}
	if fail := check(e.Freeze, v.Freeze); fail.Status != "" {
		return fail
	}
	if fail := check(e.Observation, v.Observation); fail.Status != "" {
		return fail
	}
	return check(e.Notes, v.Notes)
}

func qualified(p Principal) string {
	return url.QueryEscape(p.Issuer) + ":" + url.QueryEscape(p.Subject)
}

// Only generate closed records from typed inputs. Sorted map keys, literal
// ASCII, compact separators and one final LF match the SF-08A encoder.
type object map[string]any

func canonical(value any) string {
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		panic(err)
	} // fixed internal types only
	return out.String()
}

func delegationDigest(links []Delegation) string {
	ordered := slices.Clone(links)
	slices.SortFunc(ordered, func(a, b Delegation) int { return strings.Compare(qualified(a.To), qualified(b.To)) })
	items := make([]object, 0, len(links))
	for _, d := range ordered {
		items = append(items, object{
			"from": qualified(d.From), "to": qualified(d.To), "audience": d.Audience,
			"issuedAt": d.IssuedAt, "expiresAt": d.ExpiresAt,
		})
	}
	return pin([]byte(canonical(items))).SHA256
}

func (v Verification) presentation(id string, s Snapshot, identity Result) string {
	b := s.Bindings[0]
	files := make([]object, 0, len(v.Files))
	for _, path := range v.paths() {
		p := v.Files[path]
		files = append(files, object{"path": path, "bytes": p.Bytes, "sha256": p.SHA256})
	}
	return canonical(object{
		"version": 1, "requestId": id,
		"scope": object{
			"host": s.Scope.Host, "installationId": s.Scope.Installation, "tenantId": s.Scope.Tenant,
			"repositoryId": s.Scope.Repository, "repositoryName": v.RepositoryName,
		},
		"submitterId": qualified(identity.Submitter), "initiatorId": qualified(identity.Initiator),
		"delegationSha256": delegationDigest(s.Delegations),
		"policyRevision":   b.PolicyRevision, "verifierRevision": b.VerifierRevision,
		"publisherRevision": b.PublisherRevision, "expiresAt": v.ExpiresAt,
		"release": object{
			"commit": v.Commit, "tag": v.Tag, "targets": v.Targets, "files": files,
			"freezeSha256": v.Freeze.SHA256, "observationSha256": v.Observation.SHA256, "notesSha256": v.Notes.SHA256,
		},
	})
}
