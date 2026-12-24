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
	view         review.View
	page, cursor int
	help         bool
	options      []string
	focused      review.Component
}

// Open takes a copy through Session.View, including all nested decisions.
func Open(session review.Session) Screen {
	s := Screen{view: session.View()}
	switch s.view.Phase {
	case "scope":
		if s.view.Prompt != nil && displayable(s.view.Scope) {
			s.options = []string{"No, cancel", "Yes, inspect"}
		}
	case "practices":
		if len(s.view.Questions) == 0 {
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
			if m.ComponentDigest == s.view.Focus && m.Effective == nil {
				s.options = append(s.options, m.Observed...)
				s.options = append(s.options, "Decide later")
				break
			}
		}
	}
	return s
}

// Choice describes a focused answer for the host to check against the
// current session. It cannot grant consent or change a manager by itself.
type Choice struct {
	Prompt                         *review.Prompt
	Inspect                        bool
	PlanDigest, Component, Manager string
	Defer                          bool
}

func (s Screen) choose() Choice {
	if s.view.Phase == "scope" {
		return Choice{Prompt: s.view.Prompt, Inspect: s.cursor == 1}
	}
	c := Choice{PlanDigest: s.view.PlanDigest, Component: s.view.Focus}
	if s.cursor == len(s.options)-1 {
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
