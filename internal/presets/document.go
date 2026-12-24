package presets

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

var ErrDocument = errors.New("invalid preset document")

// Verify a supplied document against an independent pin. Never expand
// arbitrary resources. Reject duplicate keys before decoding into maps.
func checkDocument(raw []byte, expected Pin) error {
	if len(raw) > 1<<20 {
		return ErrDocument
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	if !uniqueValue(d, 0) {
		return ErrDocument
	}
	if _, err := d.Token(); err != io.EOF {
		return ErrDocument
	}
	var doc map[string]any
	if json.Unmarshal(raw, &doc) != nil {
		return ErrDocument
	}
	canonical, err := json.Marshal(doc)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(canonical)) != expected.Digest {
		return ErrPin
	}
	return nil
}

// Only the shallow, closed bundle vocabulary is supported. Token decodes
// escapes so equivalent spellings of a key cannot override one another.
func uniqueValue(d *json.Decoder, depth int) bool {
	if depth > 4 {
		return false
	}
	tok, err := d.Token()
	if err != nil {
		return false
	}
	switch tok {
	case json.Delim('{'):
		seen := map[string]bool{}
		for d.More() {
			key, err := d.Token()
			s, ok := key.(string)
			if err != nil || !ok || seen[s] || !uniqueValue(d, depth+1) {
				return false
			}
			seen[s] = true
		}
		end, err := d.Token()
		return err == nil && end == json.Delim('}')
	case json.Delim('['):
		for d.More() {
			if !uniqueValue(d, depth+1) {
				return false
			}
		}
		end, err := d.Token()
		return err == nil && end == json.Delim(']')
	default:
		switch tok.(type) {
		case bool, string:
			return true
		}
		return false
	}
}
