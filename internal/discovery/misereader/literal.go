// Package misereader projects a small literal subset of mise TOML.
// It has no access to paths, configuration loading or execution.
package misereader

import (
	"slices"
	"strings"
	"unicode/utf8"
)

type Hint struct{ Tool, Value string }
type Facts struct {
	Hints       []Hint
	Diagnostics []string
}

func (f *Facts) note(code string) {
	if !slices.Contains(f.Diagnostics, code) {
		f.Diagnostics = append(f.Diagnostics, code)
	}
}

// Parse discards every fact if any statement is malformed or outside the
// supported grammar. The keys and ignored strings never leave this call.
func Parse(content string) (Facts, bool) {
	if len(content) > 1<<20 || !utf8.ValidString(content) || strings.HasSuffix(content, "\r") {
		return Facts{}, false
	}
	var f Facts
	var table string
	keys := map[string]bool{}
	tables := map[string]bool{}
	statements := 0
	for line := range strings.SplitSeq(content, "\n") {
		line = strings.TrimSuffix(line, "\r")
		if len(line) > 4096 || strings.IndexFunc(line, func(r rune) bool { return r < 32 && r != '\t' || r == 127 }) >= 0 {
			return Facts{}, false
		}
		line = trim(line)
		if empty(line) {
			continue
		}
		statements++
		if statements > 4096 {
			return Facts{}, false
		}
		if line[0] == '[' {
			name, tail, ok := strings.Cut(line[1:], "]")
			if !ok || !empty(tail) {
				return Facts{}, false
			}
			name = trim(name)
			root, child, dotted := strings.Cut(name, ".")
			if !bare(root) || dotted && !bare(child) || tables[name] || keys[root] || keys[name] {
				return Facts{}, false
			}
			table = name
			tables[name] = true
			switch root {
			case "tasks":
				f.note("task-ignored")
			case "env":
				f.note("env-ignored")
			case "include", "includes":
				f.note("include-ignored")
			default:
				if table != "tools" {
					f.note("unsupported-table")
				}
			}
			continue
		}
		name, raw, ok := strings.Cut(line, "=")
		name = trim(name)
		if !ok || !bare(name) {
			return Facts{}, false
		}
		id := name
		if table != "" {
			id = table + "." + name
		}
		if keys[id] || tables[id] {
			return Facts{}, false
		}
		keys[id] = true
		value, ok := literal(trim(raw))
		if !ok {
			return Facts{}, false
		}
		switch {
		case name == "include" || name == "includes":
			f.note("include-ignored")
		case table == "tools":
			if (name == "go" || name == "node") && version(value) {
				f.Hints = append(f.Hints, Hint{strings.Clone(name), strings.Clone(value)})
			} else {
				f.note("unsupported-hint")
			}
		case table == "":
			f.note("unsupported-key")
		}
	}
	slices.Sort(f.Diagnostics)
	return f, true
}

func trim(s string) string { return strings.Trim(s, " \t") }
func empty(s string) bool {
	s = trim(s)
	return s == "" || s[0] == '#'
}

func bare(s string) bool {
	return s != "" && strings.IndexFunc(s, func(r rune) bool {
		return !(r == '-' || r == '_' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9')
	}) < 0
}

func version(s string) bool {
	if len(s) > 64 {
		return false
	}
	for part := range strings.SplitSeq(s, ".") {
		if part == "" || strings.Trim(part, "0123456789") != "" {
			return false
		}
	}
	return true
}

// Only a single quoted scalar can carry a preference. Consume arrays
// fully, including their closing delimiter, without collecting elements.
func literal(s string) (string, bool) {
	if !strings.HasPrefix(s, "[") {
		value, rest, ok := scalar(s)
		return value, ok && empty(rest)
	}
	s = trim(s[1:])
	for !strings.HasPrefix(s, "]") {
		_, tail, ok := scalar(s)
		if !ok {
			return "", false
		}
		s = trim(tail)
		if strings.HasPrefix(s, "]") {
			break
		}
		if !strings.HasPrefix(s, ",") {
			return "", false
		}
		s = trim(s[1:])
	}
	return "", empty(s[1:])
}

func scalar(s string) (string, string, bool) {
	if len(s) > 0 && (s[0] == '"' || s[0] == '\'') {
		v, tail, ok := strings.Cut(s[1:], s[:1])
		return v, tail, ok && (s[0] != '"' || !strings.Contains(v, "\\"))
	}
	if strings.HasPrefix(s, "true") {
		return "", s[4:], true
	}
	if strings.HasPrefix(s, "false") {
		return "", s[5:], true
	}
	return "", "", false
}
