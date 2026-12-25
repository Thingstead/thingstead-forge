package terminal

import (
	"strconv"
	"strings"

	"github.com/Thingstead/thingstead-forge/internal/review"
)

const maxLabel = 4096

func displayable(scope review.Scope) bool {
	if len(scope.Destination) > maxLabel {
		return false
	}
	for _, b := range scope.Bindings {
		if len(b.Root) > maxLabel {
			return false
		}
	}
	return true
}

// Use a reversible ASCII representation even on a Unicode host. Each
// emitted character occupies one cell, including visible escape notation.
func label(value string) string {
	if len(value) > maxLabel {
		return "[label exceeds display limit]"
	}
	quoted := strconv.QuoteToASCII(value)
	return quoted[1 : len(quoted)-1]
}

// Wrap without discarding spaces. Prefer word boundaries for prose and
// preserve every byte when a path or revision exceeds the line width.
func wrap(lines []string, width int) []string {
	var out []string
	for _, line := range lines {
		for len(line) > width {
			cut := width
			if space := strings.LastIndexByte(line[:width], ' '); space >= width/2 {
				if end := len(strings.TrimRight(line[:space], " ")); end > 0 {
					cut = end
				}
			}
			out = append(out, line[:cut])
			line = line[cut:]
		}
		out = append(out, line)
	}
	return out
}

// Render returns one complete frame. Request linear mode for a screen
// reader at any width. There are no color, cursor or timing sequences.
func (s Screen) Render(columns int, linear bool) string {
	width := min(max(columns, 1), 512)
	header := []string{"~/ Forge"}
	if s.view.Scope.Name != "" {
		header[0] += "   " + label(s.view.Scope.Name)
	}
	if s.view.Revision != "" {
		header = append(header, "Verified revision "+label(s.view.Revision))
	}
	left, right, footer := s.content(linear || width < 60, width)
	if (linear || width < 60) && len(s.options) > 0 && !s.help && !s.approving && s.panel == "" {
		footer = append([]string{"Enter a number or ? for help."}, s.shortcuts()...)
	}
	lines := wrap(header, width)
	if width >= 100 && !linear && len(right) > 0 {
		split := (width - 3) / 2
		l, r := wrap(left, split), wrap(right, width-split-3)
		for i := 0; i < max(len(l), len(r)); i++ {
			var row string
			if i < len(l) {
				row = l[i]
			}
			if i < len(r) {
				row += strings.Repeat(" ", split-len(row)) + " | " + r[i]
			}
			lines = append(lines, row)
		}
	} else {
		lines = append(lines, wrap(left, width)...)
		lines = append(lines, wrap(right, width)...)
	}
	lines = append(lines, wrap(footer, width)...)
	return strings.Join(lines, "\n") + "\n"
}
