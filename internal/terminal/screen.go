// Package terminal presents immutable review snapshots as static ASCII.
// It owns no terminal, repository, environment or approval capability.
package terminal

import (
	"strconv"

	"github.com/Thingstead/thingstead-forge/internal/review"
)

var sections = [...]string{"Overview", "Catalog", "Practices", "Readiness", "History"}

// Screen is bound to one detached view. Construct a fresh screen after a
// reducer transition. Width is a rendering input, never navigation state.
type Screen struct {
	view                                      review.View
	guided, canPrompt, approving, previewOnly bool
	page, cursor                              int
	help                                      bool
	panel                                     string
	deferOption                               bool
	options                                   []string
	focused                                   review.Component
	editable                                  []review.Component
}

// Open takes a copy through Session.View, including all nested decisions.
func Open(session review.Session) Screen {
	s := Screen{view: session.View()}
	switch s.view.Phase {
	case "scope":
		if s.view.Prompt != nil && displayable(s.view.Scope) {
			s.options = []string{"No, cancel", "Yes, inspect"}
		}
	case "review":
		byID := make(map[string]review.Component, len(s.view.Components))
		for _, c := range s.view.Components {
			byID[c.ID()] = c
		}
		for _, m := range s.view.Managers {
			if c := byID[m.ComponentDigest]; len(m.Observed) > 1 && identifiable(c) {
				s.editable = append(s.editable, c)
				s.options = append(s.options, "Edit manager")
			}
		}
	case "practices":
		if s.view.Focus == "components" {
			return s
		}
		for _, c := range s.view.Components {
			if c.ID() == s.view.Focus {
				s.focused = c
				break
			}
		}
		if !identifiable(s.focused) {
			return s
		}
		for _, m := range s.view.Managers {
			if m.ComponentDigest == s.view.Focus {
				s.options = append(s.options, m.Observed...)
				if m.Effective == nil {
					s.deferOption = true
					s.options = append(s.options, "Decide later")
				}
				break
			}
		}
	}
	return s
}

// Choice describes a focused answer for the host to check against the
// current session. It cannot grant consent or change a manager by itself.
type Choice struct {
	Prompt  *review.Prompt
	Inspect bool
	review.Answer
	Edit                                       review.Edit
	Cancel, ConfirmWrite, Write, FinishPreview bool
}

func (s Screen) choose() Choice {
	if s.approving {
		if s.previewOnly {
			return Choice{FinishPreview: s.cursor == 1, Cancel: s.cursor != 1}
		}
		return Choice{ConfirmWrite: true, Write: s.cursor == 1}
	}
	if s.view.Phase == "review" {
		return Choice{Edit: review.Edit{Generation: s.view.Generation, Component: s.editable[s.cursor].ID()}}
	}
	if s.view.Phase == "scope" {
		return Choice{Prompt: s.view.Prompt, Inspect: s.cursor == 1}
	}
	c := Choice{Answer: review.Answer{Generation: s.view.Generation, PlanDigest: s.view.PlanDigest, Component: s.view.Focus}}
	if s.deferOption && s.cursor == len(s.options)-1 {
		c.Defer = true
	} else {
		c.Manager = s.options[s.cursor]
	}
	return c
}

// Key accepts logical key names from the host. Repeats and unsupported
// controls are inert. Escape dismisses help here. Session exit belongs to
// the coordinator.
func (s Screen) Key(key string, repeat bool) (Screen, Choice) {
	if repeat {
		return s, Choice{}
	}
	if s.help {
		if key == "Esc" || key == "?" {
			s.help = false
		}
		return s, Choice{}
	}
	if key == "?" {
		s.help = true
		return s, Choice{}
	}
	if s.guided && key == "Esc" && (s.panel == "" || s.panel == "D") {
		return s, Choice{Cancel: true}
	}
	if s.panel == "D" && s.canPrompt && key == "A" {
		s.approving = true
		s.panel = ""
		s.options = []string{"No, cancel", "Yes, request write"}
		if s.previewOnly {
			s.options = []string{"No, cancel", "Finish preview"}
		}
		s.cursor = 0
		return s, Choice{}
	}
	if s.panel != "" {
		if key == "Esc" || key == s.panel {
			s.panel = ""
		}
		return s, Choice{}
	}
	if !s.approving && s.available(key) {
		s.panel = key
		return s, Choice{}
	}
	dashboard := s.view.Phase == "overview"
	n := len(s.options)
	index := &s.cursor
	if dashboard {
		n = len(sections)
		index = &s.page
	}
	if n == 0 {
		return s, Choice{}
	}
	switch key {
	case "Tab", "Down", "Right":
		*index = (*index + 1) % n
	case "Up", "Left":
		*index = (*index + n - 1) % n
	case "Enter":
		if !dashboard {
			return s, s.choose()
		}
	default:
		number, err := strconv.Atoi(key)
		if err != nil || number < 1 || number > n || strconv.Itoa(number) != key {
			return s, Choice{}
		}
		*index = number - 1
		if !dashboard {
			return s, s.choose()
		}
	}
	return s, Choice{}
}
