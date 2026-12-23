// Package rune validates reviewed, pinned profiles in memory.
package rune

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Thingstead/thingstead-forge/internal/conventions"
)

var (
	ErrProfile = errors.New("invalid profile")
	ErrPin     = errors.New("profile digest mismatch")
	ErrMissing = errors.New("missing profile reference")
	ErrCycle   = errors.New("profile inheritance cycle")
)

// Input binds a reviewed reference ID and raw SHA-256 pin to bytes supplied
// by a trusted loader. The loader must enforce checkout exclusion first.
type Input struct {
	ID, Digest string
	Data       []byte
}

// Document preserves the original bytes and digest, including inheritance.
// Sources identify declared practice and override objects in that document.
type Document struct {
	ID, Digest, Parent, JSON string
	Sources                  []string
}

// Expand validates the complete local set before returning any documents.
// Each profile has at most one parent. Walk chains iteratively so a cycle or
// a long inheritance chain cannot exhaust the call stack.
func Expand(inputs []Input) ([]Document, error) {
	byID := make(map[string]Input, len(inputs))
	ids := make([]string, 0, len(inputs))
	for _, in := range inputs {
		if _, ok := byID[in.ID]; ok || !validID(in.ID) {
			return nil, ErrProfile
		}
		byID[in.ID] = in
		ids = append(ids, in.ID)
	}
	slices.Sort(ids)
	docs := make(map[string]Document, len(inputs))
	for _, id := range ids {
		doc, err := validate(byID[id])
		if err != nil {
			return nil, err
		}
		docs[id] = doc
	}
	seen := make(map[string]bool, len(inputs)) // false while visiting, true after emission
	ordered := make([]Document, 0, len(inputs))
	for _, id := range ids {
		var chain []Document
		for id != "" {
			if done, ok := seen[id]; ok {
				if !done {
					return nil, ErrCycle
				}
				break
			}
			doc, ok := docs[id]
			if !ok {
				return nil, ErrMissing
			}
			seen[id] = false
			chain = append(chain, doc)
			id = doc.Parent
		}
		for _, doc := range slices.Backward(chain) {
			ordered = append(ordered, doc)
			seen[doc.ID] = true
		}
	}
	return ordered, nil
}

func validID(id string) bool {
	return id != "" && strings.TrimSpace(id) == id && utf8.ValidString(id) && !strings.ContainsFunc(id, unicode.IsControl)
}

func validate(in Input) (Document, error) {
	if len(in.Data) > 1<<20 || !utf8.Valid(in.Data) {
		return Document{}, ErrProfile
	}
	if fmt.Sprintf("%x", sha256.Sum256(in.Data)) != in.Digest {
		return Document{}, ErrPin
	}
	top := object(in.Data)
	spec := object(top["spec"])
	if spec == nil {
		return Document{}, ErrProfile
	}
	doc := Document{ID: in.ID, Digest: in.Digest, JSON: string(in.Data)}
	if parent, ok := spec["extends"]; ok {
		if json.Unmarshal(parent, &doc.Parent) != nil || !validID(doc.Parent) {
			return Document{}, ErrProfile
		}
		delete(spec, "extends")
	}
	// SF-05 validates only self-contained profiles. Remove the reference for
	// validation alone. Never use the projected bytes for provenance.
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if enc.Encode(spec) != nil {
		return Document{}, ErrProfile
	}
	top["spec"] = bytes.Clone(buf.Bytes())
	buf.Reset()
	if enc.Encode(top) != nil {
		return Document{}, ErrProfile
	}
	if _, err := conventions.ParseProfile(bytes.TrimSpace(buf.Bytes())); err != nil {
		return Document{}, ErrProfile
	}
	for _, field := range []string{"practices", "overrides"} {
		var rules []json.RawMessage
		if raw, ok := spec[field]; ok {
			if json.Unmarshal(raw, &rules) != nil {
				return Document{}, ErrProfile
			}
			for i := range rules {
				doc.Sources = append(doc.Sources, fmt.Sprintf("%s#/spec/%s/%d", in.Digest, field, i))
			}
		}
	}
	return doc, nil
}

// Reject duplicate envelope keys before extracting extends. Keep nested
// objects raw so the strict SF-05 decoder sees their original keys.
func object(raw []byte) map[string]json.RawMessage {
	d := json.NewDecoder(bytes.NewReader(raw))
	if tok, err := d.Token(); err != nil || tok != json.Delim('{') {
		return nil
	}
	fields := map[string]json.RawMessage{}
	for d.More() {
		tok, err := d.Token()
		key, ok := tok.(string)
		if err != nil || !ok || fields[key] != nil {
			return nil
		}
		var v json.RawMessage
		if d.Decode(&v) != nil {
			return nil
		}
		fields[key] = v
	}
	if _, err := d.Token(); err != nil {
		return nil
	}
	if _, err := d.Token(); err != io.EOF {
		return nil
	}
	return fields
}
