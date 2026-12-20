package knowledge

import (
	"bytes"
	"regexp"
	"strings"
	"unicode/utf8"

	"go.yaml.in/yaml/v4"
	"go.yaml.in/yaml/v4/plugin/loaderlimits"
)

var decimal = regexp.MustCompile(`^[1-9][0-9]*$`)

func decode(data []byte, d *Decision) bool {
	if !utf8.Valid(data) || bytes.HasPrefix(data, []byte("\ufeff")) {
		return false
	}
	doc := parse(data)
	return doc != nil && doc.Load(d, yaml.WithKnownFields(), yaml.WithUniqueKeys()) == nil
}

func parse(data []byte) *yaml.Node {
	var doc yaml.Node
	limit := loaderlimits.New(loaderlimits.DepthValue(16))
	if yaml.Load(data, &doc, yaml.WithPlugin(limit)) != nil || doc.Kind != yaml.DocumentNode || len(doc.Content) != 1 {
		return nil
	}

	// Directives and a bare ! can lose their syntax during composition.
	// Consult the original spelling at node starts, never search prose for !.
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	p := profile{marks: make(map[int][]rune)}
	for i, line := range lines {
		if strings.ContainsRune(line, '!') {
			p.marks[i+1] = []rune(line)
		}
		if strings.HasPrefix(line, "%") || strings.ContainsAny(line, "\r\u0085\u2028\u2029") {
			return nil
		}
	}
	if !p.allowed(&doc, 0, false) {
		return nil
	}
	return &doc
}

type profile struct {
	marks map[int][]rune
	nodes int
}

func (p *profile) allowed(n *yaml.Node, depth int, number bool) bool {
	p.nodes++
	if p.nodes > 256 || n.Anchor != "" || n.Style&yaml.TaggedStyle != 0 || n.Tag == "!" {
		return false
	}
	if n.Kind == yaml.DocumentNode {
		return p.allowed(n.Content[0], depth, false)
	}
	if line, ok := p.marks[n.Line]; ok && (n.Column < 1 || n.Column > len(line) || line[n.Column-1] == '!') {
		return false
	}
	if number {
		return n.Kind == yaml.ScalarNode && n.ShortTag() == "!!int" && n.Style == 0 && decimal.MatchString(n.Value)
	}
	if n.Kind == yaml.ScalarNode {
		return n.ShortTag() == "!!str"
	}
	if depth >= 16 {
		return false
	}
	switch n.Kind {
	case yaml.SequenceNode:
		for _, child := range n.Content {
			if !p.allowed(child, depth+1, false) {
				return false
			}
		}
	case yaml.MappingNode:
		seen := make(map[string]bool)
		for i := 0; i < len(n.Content); i += 2 {
			key := n.Content[i]
			if key.Kind != yaml.ScalarNode || !p.allowed(key, depth+1, false) || key.Value == "<<" || seen[key.Value] {
				return false
			}
			seen[key.Value] = true
			if !p.allowed(n.Content[i+1], depth+1, key.Value == "version" || key.Value == "line") {
				return false
			}
		}
	default:
		return false
	}
	return true
}
