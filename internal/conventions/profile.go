// Package conventions resolves reviewed, in-memory engineering practices.
package conventions

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

var ErrProfile = errors.New("invalid or unsupported discovery profile")
var repoID = regexp.MustCompile(`^[a-z][a-z0-9-]{0,62}(/[a-z][a-z0-9-]{0,62})?$`)

// Profile stores only validated rules. Workflow and task metadata is inert.
type Profile struct {
	digest    string
	practices []practice
	overrides []override
}

type practice struct {
	stack, path, fallback string
	managers, tests       []string
}

type override struct {
	repository, path, manager string
	tests                     []string
}

type fields map[string]json.RawMessage

// Standard struct decoding silently accepts case variants and duplicate keys.
// Inspect every object explicitly before extracting its fields.
func decodeObject(raw []byte, keys ...string) fields {
	d := json.NewDecoder(bytes.NewReader(raw))
	if tok, err := d.Token(); err != nil || tok != json.Delim('{') {
		return nil
	}
	result := fields{}
	for d.More() {
		tok, err := d.Token()
		key, ok := tok.(string)
		if err != nil || !ok || result[key] != nil || !slices.Contains(keys, key) {
			return nil
		}
		var value json.RawMessage
		if d.Decode(&value) != nil {
			return nil
		}
		result[key] = value
	}
	if _, err := d.Token(); err != nil {
		return nil
	}
	if _, err := d.Token(); err != io.EOF {
		return nil
	}
	return result
}

func (f fields) text(k string) string {
	var s string
	if json.Unmarshal(f[k], &s) != nil || strings.TrimSpace(s) == "" {
		return ""
	}
	return s
}

func (f fields) optionalText(k string) bool { return f[k] == nil || f.text(k) != "" }

// Keep rule values identical to their source for pointer verification.
// A differently cased stack must not silently bypass a constraint.
func canonical(s string) bool {
	return s != "" && strings.TrimSpace(s) == s && strings.ToLower(s) == s && !strings.ContainsFunc(s, unicode.IsControl)
}

func (f fields) list(k string) []string {
	var v []string
	if json.Unmarshal(f[k], &v) != nil {
		return nil
	}
	for _, s := range v {
		if !canonical(s) {
			return nil
		}
	}
	return v
}

func (f fields) objects(k string) []json.RawMessage {
	var items []json.RawMessage
	if f[k] == nil && k != "practices" {
		return []json.RawMessage{}
	}
	if json.Unmarshal(f[k], &items) != nil {
		return nil
	}
	return items
}

func validDirectory(p string) bool {
	return fs.ValidPath(p) && !strings.ContainsAny(p, `\:*?[]`) && !strings.ContainsFunc(p, unicode.IsControl)
}

// ParseProfile accepts nil for an absent profile. Supplied bytes must contain
// one complete self-contained Profile, including the required practices array.
func ParseProfile(raw []byte) (Profile, error) {
	if raw == nil {
		return Profile{}, nil
	}
	if len(raw) > 1<<20 || !utf8.Valid(raw) {
		return Profile{}, ErrProfile
	}
	doc := decodeObject(raw, "apiVersion", "kind", "metadata", "spec")
	meta := decodeObject(doc["metadata"], "name", "version")
	if doc.text("apiVersion") != "factory/v1alpha1" || doc.text("kind") != "Profile" || meta.text("name") == "" || !meta.optionalText("version") {
		return Profile{}, ErrProfile
	}
	spec := decodeObject(doc["spec"], "practices", "overrides", "environment", "workflow", "release", "miseTasks")
	if spec["environment"] != nil && !slices.Contains([]string{"native", "auto", "mise"}, spec.text("environment")) {
		return Profile{}, ErrProfile
	}
	rules, choices, tasks := spec.objects("practices"), spec.objects("overrides"), spec.objects("miseTasks")
	if rules == nil || choices == nil || tasks == nil || !spec.optionalText("workflow") || !spec.optionalText("release") {
		return Profile{}, ErrProfile
	}
	for _, item := range tasks {
		t := decodeObject(item, "component", "check", "task")
		if t.text("component") == "" || t.text("check") == "" || t.text("task") == "" {
			return Profile{}, ErrProfile
		}
	}
	p := Profile{digest: fmt.Sprintf("%x", sha256.Sum256(raw))}
	for _, item := range rules {
		f := decodeObject(item, "stack", "path", "allowedManagers", "defaultManager", "testFrameworks")
		r := practice{
			stack: f.text("stack"), path: f.text("path"), fallback: f.text("defaultManager"),
			managers: f.list("allowedManagers"), tests: f.list("testFrameworks"),
		}
		if !canonical(r.stack) || (r.path != "**" && !validDirectory(r.path)) ||
			!canonical(r.fallback) || r.managers == nil || r.tests == nil {
			return Profile{}, ErrProfile
		}
		p.practices = append(p.practices, r)
	}
	for _, item := range choices {
		f := decodeObject(item, "repository", "path", "manager", "tests")
		o := override{repository: f.text("repository"), path: f.text("path"), manager: f.text("manager"), tests: f.list("tests")}
		if !repoID.MatchString(o.repository) || !validDirectory(o.path) || !canonical(o.manager) || o.tests == nil {
			return Profile{}, ErrProfile
		}
		p.overrides = append(p.overrides, o)
	}
	return p, nil
}
