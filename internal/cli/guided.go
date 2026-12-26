package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"sync/atomic"

	"github.com/Thingstead/thingstead-forge/internal/review"
	"github.com/Thingstead/thingstead-forge/internal/terminal"
)

// Internal composition seam for the SF-27 rehearsal. No public init route.
type reviewInput struct {
	Scope               review.Scope
	Format              string
	InputTTY, OutputTTY bool
	ExternalPlan        []byte
}

// Awaiting verification is an internal state, never a process exit.
const awaitingVerification = -1

type reviewOutput struct {
	Exit           int
	Stdout, Stderr string
}

func refused(exit int) reviewOutput {
	reason := map[int]string{2: "invalid_input", 3: "unsafe_or_unreadable", 4: "incomplete", 6: "stale", 7: "recovery_required", 130: "cancelled"}[exit]
	return reviewOutput{Exit: exit, Stderr: reason + "\n"}
}

// The coordinator supplies trusted identities, never renderer values.
// Roots binds the ordered repository handles. Destination includes the
// workspace handle, baseline revision and owned file identities.
type localPins struct{ Actor, Roots, Destination, Grants, Resources string }

func (p localPins) complete() bool {
	return p.Actor != "" && p.Roots != "" && p.Destination != "" && p.Grants != "" && p.Resources != ""
}

type projection struct {
	stale    bool
	snapshot review.Snapshot
	pins     localPins
}

// A successful readKey acknowledges presentation of the entire supplied
// frame. The host must report clipping or input loss as an error.
type reviewHost struct {
	previewOnly bool
	observe     func(context.Context, review.Scope, selection) projection
	enter       func() (restore func(), err error)
	readKey     func(context.Context, string) (key string, repeat bool, err error)
	// pending displays the whole frame and routes interrupt keys without
	// consuming a prompt answer. Its stop function detaches and joins the
	// listener, including on partial setup. observe must honor cancellation.
	pending func(frame string, onKey func(string)) (stop func() error, err error)
	width   int
	linear  bool
	offer   func(intent) handoffState
}

// No success status exists until SF-28 supplies a verified receipt.
type handoffState uint8

const (
	// The synthetic sink guarantees no durable intent or continuing work.
	// Until SF-28, waiting is cancellable even after a successful claim.
	waiting handoffState = iota + 1
	// Durable intent or uncertainty takes precedence over interruption.
	recoveryRequired
	// The sink confirmed cancellation before commit and discarded staging.
	cancelledBeforeCommit
)

type boundReview struct {
	scope review.Scope
	pins  localPins
	plan  string
	files []review.Diff
}

// Only the trusted synthetic sink receives this local, one-use function.
type intent func() (boundReview, bool)

// Consume within the synchronous offer. Copies share one claim and a
// retained callback cannot revive a declined or cancelled request.
func handoff(ctx context.Context, offer func(intent) handoffState, b boundReview) reviewOutput {
	var pending atomic.Pointer[boundReview]
	pending.Store(&b)
	defer pending.Store(nil)
	claim := func() (boundReview, bool) {
		if ctx.Err() != nil {
			return boundReview{}, false
		}
		value := pending.Swap(nil)
		if value == nil {
			return boundReview{}, false
		}
		return *value, true
	}
	if ctx.Err() != nil {
		return refused(130)
	}
	state := offer(claim)
	unclaimed := pending.Swap(nil) != nil
	switch state {
	case cancelledBeforeCommit:
		return refused(130)
	case waiting:
		if ctx.Err() != nil {
			return refused(130)
		}
	default:
		return refused(7)
	}
	if unclaimed {
		return refused(6)
	}
	return reviewOutput{Exit: awaitingVerification}
}

// Plan fields are already in canonical order. Insert the computed digest
// using a sorted JSON object, with no local annotations or trailing LF.
func canonical(plan review.Plan, digest string) string {
	b, _ := json.Marshal(plan)
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(b, &obj); err != nil {
		panic(err)
	}
	obj["planDigest"], _ = json.Marshal(digest)
	b, _ = json.Marshal(obj)
	return string(b)
}

func preview(p review.Plan, wire, format string) reviewOutput {
	out := reviewOutput{}
	if p.Outcome == "needs_decision" {
		out.Exit = 5
	}
	if format == "json" {
		out.Stdout = wire + "\n"
		return out
	}
	var text strings.Builder
	fmt.Fprintf(&text, "Preview only   %s   %s\n", p.Workspace, p.Outcome)
	for _, c := range p.Changes {
		fmt.Fprintf(&text, "%s %s (%s)\n", c.Action, c.Path, c.Reason)
	}
	for _, d := range p.Decisions {
		value := "unset"
		if d.Effective != nil {
			value = *d.Effective
		}
		fmt.Fprintf(&text, "%s %s   %s (%s)\n", d.Repository, d.ComponentDigest, value, d.Reason)
	}
	fmt.Fprintf(&text, "Local %s   Deployment %s\n", p.Readiness.Local, p.Readiness.Deployment)
	text.WriteString(wire + "\n")
	out.Stdout = text.String()
	return out
}

func runReview(ctx context.Context, in reviewInput, h reviewHost) reviewOutput {
	if in.ExternalPlan != nil || (in.Format != "" && in.Format != "text" && in.Format != "json") {
		return refused(2)
	}
	s, _ := review.Reduce(review.Start(), review.Select{Scope: in.Scope})
	v := s.View()
	if v.Phase == "stopped" {
		return refused(v.Exit)
	}
	interactive := in.Format != "json" && in.InputTTY && in.OutputTTY
	if ctx.Err() != nil {
		return refused(130)
	}
	if h.observe == nil {
		return refused(4)
	}
	if !interactive {
		// Explicit automation inputs authorize inspection only. No terminal
		// callbacks or intent consumer are reachable from this path.
		s, req := review.Reduce(s, review.Confirm{Prompt: v.Prompt, Inspect: true})
		scope, ok := s.ScopeFor(req)
		if !ok {
			return refused(4)
		}
		p := h.observe(ctx, scope, selection{})
		if ctx.Err() != nil {
			return refused(130)
		}
		s, _ = review.Reduce(s, review.Result{Request: req, Snapshot: p.snapshot})
		v = s.View()
		if v.Phase == "stopped" {
			return refused(v.Exit)
		}
		if v.PlanDigest == "" {
			return refused(4)
		}
		return preview(p.snapshot.Plan, canonical(p.snapshot.Plan, v.PlanDigest), in.Format)
	}
	if h.enter == nil || h.readKey == nil || h.pending == nil || h.width <= 0 {
		return refused(4)
	}
	restore, err := h.enter()
	if restore != nil {
		defer restore()
	}
	if err != nil || restore == nil {
		return refused(3)
	}
	return guide(ctx, s, h)
}

type selection struct{ Component, Manager string }

// Each observation has its own cancellation scope. The listener must be
// detached before a result can reach the next prompt or the handoff.
func (h reviewHost) observePending(ctx context.Context, session review.Session, scope review.Scope, selected selection) (p projection, exit int) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	frame := terminal.Pending(session, h.width)
	if h.previewOnly && session.View().Phase == "review" {
		frame = terminal.PreviewPending(session, h.width)
	}
	stop, err := h.pending(frame, func(key string) {
		if key == "Esc" || key == "Ctrl+C" {
			cancel()
		}
	})
	if stop == nil {
		return projection{}, 3
	}
	defer func() {
		if stop() != nil {
			p, exit = projection{}, 3
		} else if ctx.Err() != nil {
			p, exit = projection{}, 130
		}
	}()
	if err != nil {
		return projection{}, 3
	}
	if ctx.Err() != nil {
		return projection{}, 130
	}
	p = h.observe(ctx, scope, selected)
	if p.stale {
		return projection{}, 6
	}
	return p, 0
}

func guide(ctx context.Context, s review.Session, h reviewHost) reviewOutput {
	open := terminal.Guided
	var displayed review.Plan
	if h.previewOnly {
		open = terminal.Preview
	}
	screen := open(s)
	var selected selection
	var pins localPins
	var wire string
	for {
		if ctx.Err() != nil {
			return refused(130)
		}
		key, repeat, err := h.readKey(ctx, screen.Render(h.width, h.linear))
		if ctx.Err() != nil || key == "Ctrl+C" {
			return refused(130)
		}
		if err != nil {
			return refused(3)
		}
		next, c := screen.Key(key, repeat)
		screen = next
		switch {
		case c.Cancel || c.ConfirmWrite && !c.Write:
			return refused(130)
		case c.FinishPreview && h.previewOnly:
			return finishPreview(ctx, h, s, selected, pins, displayed, wire)
		case c.ConfirmWrite:
			if h.previewOnly {
				return refused(3)
			}
			return recheck(ctx, h, s, selected, pins, wire)
		case c.Edit.Generation != nil:
			s, _ = review.Reduce(s, c.Edit)
		case c.Prompt != nil:
			pending, req := review.Reduce(s, review.Confirm{Prompt: c.Prompt, Inspect: c.Inspect})
			scope, ok := pending.ScopeFor(req)
			if !ok {
				return refused(130)
			}
			p, exit := h.observePending(ctx, pending, scope, selected)
			if exit != 0 {
				return refused(exit)
			}
			s, _ = review.Reduce(pending, review.Result{Request: req, Snapshot: p.snapshot})
			pins = p.pins
			if digest := s.View().PlanDigest; digest != "" {
				displayed = p.snapshot.Plan
				wire = canonical(displayed, digest)
			}
		case c.Answer.Generation != nil:
			pending, req := s.Choose(c.Answer)
			if pending.View().Exit == 5 {
				if h.previewOnly {
					return finishPreview(ctx, h, s, selected, pins, displayed, wire)
				}
				return reviewOutput{Exit: 5, Stderr: "needs_decision\n"}
			}
			if req == (review.Replan{}) {
				return refused(6)
			}
			a := req.Answer()
			selected = selection{a.Component, a.Manager}
			p, exit := h.observePending(ctx, pending, pending.View().Scope, selected)
			if exit != 0 {
				return refused(exit)
			}
			s, _ = review.Reduce(pending, review.Replanned{Request: req, Snapshot: p.snapshot})
			if ctx.Err() != nil {
				return refused(130)
			}
			if s.View().Phase != "stopped" && p.pins != pins {
				return refused(6)
			}
			if digest := s.View().PlanDigest; digest != "" {
				displayed = p.snapshot.Plan
				wire = canonical(displayed, digest)
			}
		default:
			continue
		}
		if ctx.Err() != nil {
			return refused(130)
		}
		v := s.View()
		if v.Phase == "stopped" {
			return refused(v.Exit)
		}
		if !h.previewOnly && v.Phase == "review" && len(v.Diffs) > 0 && (!pins.complete() || h.offer == nil) {
			return refused(6)
		}
		if v.Phase == "review" && len(v.Diffs) == 0 {
			return reviewOutput{Exit: 0, Stdout: "No changes.\n"}
		}
		if v.PlanDigest == "" && v.Phase != "practices" {
			return refused(4)
		}
		screen = open(s)
	}
}

// Refresh against the identical selected scope and choices immediately
// before issuing a proposal. The host serializes this with cancellation.
func recheck(ctx context.Context, h reviewHost, s review.Session, selected selection, pins localPins, wire string) reviewOutput {
	v := s.View()
	if v.Phase != "review" || len(v.Diffs) == 0 || v.Readiness.Local != "ready" || !pins.complete() || h.offer == nil {
		return refused(6)
	}
	fresh, _ := review.Reduce(review.Start(), review.Select{Scope: v.Scope})
	fresh, req := review.Reduce(fresh, review.Confirm{Prompt: fresh.View().Prompt, Inspect: true})
	scope, ok := fresh.ScopeFor(req)
	if !ok {
		return refused(6)
	}
	p, exit := h.observePending(ctx, s, scope, selected)
	if exit != 0 {
		return refused(exit)
	}
	if ctx.Err() != nil {
		return refused(130)
	}
	fresh, _ = review.Reduce(fresh, review.Result{Request: req, Snapshot: p.snapshot})
	now := fresh.View()
	if now.Phase == "stopped" {
		return refused(now.Exit)
	}
	v.Generation, now.Generation = nil, nil
	if p.pins != pins || !reflect.DeepEqual(v, now) || wire != canonical(p.snapshot.Plan, now.PlanDigest) {
		return refused(6)
	}
	return handoff(ctx, h.offer, boundReview{v.Scope, pins, wire, v.Diffs})
}

// Reobserve at deliberate finish. No handoff, even when the new projection
// is identical. A changed plan requires a new review.
func finishPreview(ctx context.Context, h reviewHost, s review.Session, selected selection, pins localPins, displayed review.Plan, wire string) reviewOutput {
	p, exit := h.observePending(ctx, s, s.View().Scope, selected)
	if exit != 0 {
		return refused(exit)
	}
	if !p.snapshot.Safe {
		return refused(3)
	}
	if !p.snapshot.Complete {
		return refused(4)
	}
	if p.snapshot.Details == nil || p.snapshot.Details.DeploymentExpired != s.View().DeploymentExpired ||
		p.pins != pins || !reflect.DeepEqual(p.snapshot.Plan, displayed) {
		return refused(6)
	}
	return preview(displayed, wire, "text")
}
