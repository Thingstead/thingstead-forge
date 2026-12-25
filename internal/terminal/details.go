package terminal

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Thingstead/thingstead-forge/internal/review"
)

func (s Screen) available(key string) bool {
	switch key {
	case "E":
		return len(s.view.Sources) > 0
	case "D":
		return len(s.view.Diffs) > 0
	case "L":
		return len(s.view.Suggestions) > 0
	}
	return false
}

func (s Screen) shortcuts() []string {
	if s.approving {
		return nil
	}
	var out []string
	for _, entry := range []string{"E Evidence", "D Diff", "L Relationship suggestions"} {
		if s.available(entry[:1]) {
			out = append(out, entry)
		}
	}
	return out
}

// ExpandedFiles returns exact, unwrapped local text only for the open
// diff panel. Never include it in a portable plan or diagnostics.
func (s Screen) ExpandedFiles() []review.Diff {
	if s.panel != "D" || s.help {
		return nil
	}
	return append([]review.Diff(nil), s.view.Diffs...)
}

func (s Screen) expanded(width int) []string {
	v := s.view
	var lines []string
	switch s.panel {
	case "E":
		lines = []string{"Manager evidence"}
		for _, c := range v.Components {
			id := c.ID()
			if v.Phase == "practices" && v.Focus != "components" && v.Focus != id {
				continue
			}
			for _, m := range v.Managers {
				if m.ComponentDigest != id {
					continue
				}
				lines = append(lines, identity(c)...)
				for _, src := range v.Sources {
					if src.Component == id {
						lines = append(lines, label(src.Manager)+"   "+localPath(src.Path))
					}
				}
				lines = append(lines, "Configured "+value(m.Configured), "Effective "+value(m.Effective), "Reason "+label(m.Reason))
			}
		}
	case "L":
		lines = []string{"Inferred suggestions", "No declared evidence. No edge added."}
		for _, link := range v.Suggestions {
			for _, id := range []string{link.Source, link.Target} {
				for _, c := range v.Components {
					if c.ID() == id {
						lines = append(lines, identity(c)...)
						break
					}
				}
			}
		}
	case "D":
		lines = []string{"Local diff"}
		for _, d := range s.ExpandedFiles() {
			lines = append(lines, d.Action+" "+d.Path, "Owner   Forge", "Reason  "+d.Reason)
			if d.Action == "update" {
				lines = append(lines, version("Before", d.Before, width)...)
			}
			lines = append(lines, version("After", d.After, width)...)
		}
	}
	return lines
}

func version(name, text string, width int) []string {
	const missing = "[no final newline]"
	const prefix, continuation = "Line |", "More |"
	body := strings.TrimSuffix(text, "\n")
	header := fmt.Sprintf("%s (%d bytes)", name, len(text))
	var framed bool
	for line := range strings.SplitSeq(body, "\n") {
		if len(line) > width || strings.HasSuffix(line, " ") || line == missing ||
			strings.HasPrefix(line, prefix) || strings.HasPrefix(line, continuation) {
			framed = true
			break
		}
	}
	// Frame every row of a wrapped version so literal marker text stays
	// inside the gutter. Diffs always use the full panel width.
	size := width - len(prefix) - 1
	lines := []string{header}
	switch {
	case !framed:
		lines = append(lines, strings.Split(body, "\n")...)
	case size < 1:
		lines[0] += " quoted"
		lines = append(lines, strconv.Quote(text))
	default:
		lines[0] += " framed"
		for line := range strings.SplitSeq(body, "\n") {
			mark := prefix
			for len(line) > size {
				lines = append(lines, mark+line[:size]+"|")
				line = line[size:]
				mark = continuation
			}
			lines = append(lines, mark+line+"|")
		}
	}
	if !strings.HasSuffix(text, "\n") {
		lines = append(lines, missing)
	}
	return lines
}
