// Package homebrew classifies a deliberately small, literal formula grammar.
package homebrew

import (
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"
)

type Reference struct {
	Observation  string
	Line         int
	Tag, Archive string
}

var (
	classLine = regexp.MustCompile(`^class[ \t]+[A-Z][a-zA-Z0-9]*[ \t]+<[ \t]+Formula$`)
	urlLine   = regexp.MustCompile(`^url[ \t]+("[^"]+"|'[^']+')$`)
	segment   = regexp.MustCompile(`^[a-zA-Z0-9_.-]+$`)
	host      = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9-]*[A-Za-z0-9])?(\.[A-Za-z0-9]([A-Za-z0-9-]*[A-Za-z0-9])?)*$`)
)

func validSegment(s string) bool { return s != "." && s != ".." && segment.MatchString(s) }

func ValidSource(s string) bool {
	owner, repo, ok := strings.Cut(s, "/")
	return ok && validSegment(owner) && validSegment(repo)
}

// Inspect counts physical lines before discarding comments and whitespace.
func Inspect(data []byte, source string) Reference {
	unsupported := Reference{Observation: "unsupported"}
	if !utf8.Valid(data) || !ValidSource(source) {
		return unsupported
	}
	var lines [3]string
	count, lineNumber := 0, 0
	for i, line := range strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n") {
		if strings.ContainsAny(line, "\r\x00") {
			return unsupported
		}
		line = strings.Trim(line, " \t")
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if count == len(lines) {
			return unsupported
		}
		if count == 1 {
			lineNumber = i + 1
		}
		lines[count] = line
		count++
	}
	if !classLine.MatchString(lines[0]) || lines[2] != "end" {
		return unsupported
	}
	match := urlLine.FindStringSubmatch(lines[1])
	if match == nil {
		return unsupported
	}
	literal := match[1][1 : len(match[1])-1]
	if strings.ContainsAny(literal, "%?#\\") {
		return unsupported
	}
	u, err := url.Parse(literal)
	if err != nil || u.Scheme != "https" || u.User != nil || !host.MatchString(u.Host) {
		return unsupported
	}
	parts := strings.Split(strings.TrimPrefix(u.Path, "/"), "/")
	if len(parts) != 6 || parts[2] != "releases" || parts[3] != "download" {
		return unsupported
	}
	for _, s := range parts {
		if !validSegment(s) {
			return unsupported
		}
	}
	archive := parts[5]
	if !(strings.HasSuffix(archive, ".zip") && len(archive) > 4 || strings.HasSuffix(archive, ".tar.gz") && len(archive) > 7) {
		return unsupported
	}
	if !strings.EqualFold(u.Host, "github.com") || !strings.EqualFold(parts[0]+"/"+parts[1], source) {
		return Reference{Observation: "unrelated"}
	}
	return Reference{Observation: "matched", Line: lineNumber, Tag: parts[4], Archive: archive}
}
