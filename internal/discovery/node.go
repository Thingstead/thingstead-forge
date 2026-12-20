package discovery

import (
	"bytes"
	"encoding/json"
	"io"
	"regexp"
	"strings"
	"unicode/utf8"
)

var managerLiteral = regexp.MustCompile(`^([a-zA-Z]+)(@[0-9A-Za-z][0-9A-Za-z.+_-]*)?$`)

// Only direct fields are inspected. Reject duplicate keys rather than
// selecting whichever value happens to occur last.
func object(data []byte) (map[string]json.RawMessage, bool) {
	d := json.NewDecoder(bytes.NewReader(data))
	start, err := d.Token()
	if err != nil || start != json.Delim('{') {
		return nil, false
	}
	fields := map[string]json.RawMessage{}
	for d.More() {
		tok, err := d.Token()
		key, ok := tok.(string)
		if err != nil || !ok || fields[key] != nil {
			return nil, false
		}
		var value json.RawMessage
		if d.Decode(&value) != nil {
			return nil, false
		}
		fields[key] = value
	}
	if _, err := d.Token(); err != nil {
		return nil, false
	}
	_, err = d.Token()
	return fields, err == io.EOF
}

func readNode(data []byte, c *Component) bool {
	if !utf8.Valid(data) {
		return false
	}
	fields, ok := object(data)
	if !ok {
		return false
	}
	if raw, exists := fields["packageManager"]; exists {
		var literal string
		if json.Unmarshal(raw, &literal) == nil {
			if m := managerLiteral.FindStringSubmatch(literal); m != nil {
				switch name := strings.ToLower(m[1]); name {
				case "npm", "pnpm", "yarn", "bun":
					c.DeclaredManager = name
					c.Managers = append(c.Managers, name)
				}
			}
		}
		c.UnsupportedManager = c.DeclaredManager == ""
	}
	for _, key := range []string{"dependencies", "devDependencies"} {
		raw, exists := fields[key]
		if !exists {
			continue
		}
		deps, ok := object(raw)
		if !ok {
			return false
		}
		for name, version := range deps {
			if len(version) == 0 || version[0] != '"' {
				return false
			}
			switch strings.ToLower(name) {
			case "jest", "vitest":
				c.Tests = append(c.Tests, strings.ToLower(name))
			}
		}
	}
	return true
}
