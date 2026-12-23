// Package goreader recognizes a conservative subset of go.mod from bounded
// bytes. It never resolves imports or returns names or replacement targets.
package goreader

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

type Facts struct {
	Minimum, Toolchain string
	IgnoredReplace     bool
}

var (
	majorSuffix = regexp.MustCompile(`/v([0-9.]+)$`)
	localTarget = regexp.MustCompile(`^[A-Za-z0-9_./-]+$`)
	modulePath  = regexp.MustCompile(`^[A-Za-z0-9_-][A-Za-z0-9_.-]*(/[A-Za-z0-9_.-]+)*$`)
	minimum     = regexp.MustCompile(`^1\.(0|[1-9][0-9]*)(\.(0|[1-9][0-9]*))?$`)
	release     = regexp.MustCompile(`^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9]{14}-[0-9a-f]{12})?$`)
)

// Parse recognizes literal, unquoted declarations, require groups and local
// replacements. A false result always discards the entire partial projection.
func Parse(content string) (Facts, bool) {
	if len(content) > 1<<20 || !utf8.ValidString(content) || strings.ContainsAny(content, "\x00\uFEFF") {
		return Facts{}, false
	}
	var facts Facts
	replacements := make(map[string]string)
	var module, group bool
	count := 0
	for line := range strings.SplitSeq(content, "\n") {
		if len(line) > 4096 {
			return Facts{}, false
		}
		line, _, _ = strings.Cut(line, "//")
		line = strings.Trim(line, " \t\r")
		if line == "" {
			continue
		}
		count++
		if count > 4096 {
			return Facts{}, false
		}
		for i := 0; i < len(line); i++ {
			if line[i] >= 127 || line[i] < 32 && line[i] != '\t' {
				return Facts{}, false
			}
		}
		if group && line == ")" {
			group = false
			continue
		}
		fields := strings.Fields(line)
		if group {
			if !requirement(fields) {
				return Facts{}, false
			}
			continue
		}
		if len(fields) < 2 {
			return Facts{}, false
		}
		value := fields[1]
		switch fields[0] {
		case "module":
			if module || len(fields) != 2 || !validPath(value) {
				return Facts{}, false
			}
			module = true
		case "go":
			if facts.Minimum != "" || len(fields) != 2 || !minimum.MatchString(value) {
				return Facts{}, false
			}
			facts.Minimum = value
		case "toolchain":
			if facts.Toolchain != "" || len(fields) != 2 || !strings.HasPrefix(value, "go") || !minimum.MatchString(value[2:]) {
				return Facts{}, false
			}
			facts.Toolchain = value
		case "require":
			if len(fields) == 2 && value == "(" {
				group = true
			} else if !requirement(fields[1:]) {
				return Facts{}, false
			}
		case "replace":
			if len(fields) != 4 || !validPath(value) || fields[2] != "=>" || !localPath(fields[3]) {
				return Facts{}, false
			}
			// Compare literal targets only within this file. Never resolve them.
			if prior, seen := replacements[value]; seen && prior != fields[3] {
				return Facts{}, false
			}
			replacements[value] = fields[3]
		default:
			return Facts{}, false
		}
	}
	if group || !module {
		return Facts{}, false
	}
	facts.IgnoredReplace = len(replacements) != 0
	return facts, true
}

func requirement(fields []string) bool {
	if len(fields) != 2 || !validPath(fields[0]) || !release.MatchString(fields[1]) {
		return false
	}
	major, _, _ := strings.Cut(fields[1], ".")
	if suffix := majorSuffix.FindStringSubmatch(fields[0]); suffix != nil {
		return major == "v"+suffix[1]
	}
	return major == "v0" || major == "v1"
}

func validPath(value string) bool {
	// gopkg.in has a separate major-version grammar.
	if !modulePath.MatchString(value) || strings.HasPrefix(value, "gopkg.in/") {
		return false
	}
	if suffix := majorSuffix.FindStringSubmatch(value); suffix != nil {
		if strings.Contains(suffix[1], ".") || suffix[1][0] == '0' || suffix[1] == "1" {
			return false
		}
	}
	for part := range strings.SplitSeq(value, "/") {
		if strings.HasPrefix(part, ".") || strings.HasSuffix(part, ".") {
			return false
		}
	}
	return true
}

func localPath(value string) bool {
	if !localTarget.MatchString(value) {
		return false
	}
	return value == "." || value == ".." || strings.HasPrefix(value, "./") || strings.HasPrefix(value, "../") || strings.HasPrefix(value, "/")
}
