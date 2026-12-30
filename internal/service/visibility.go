// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// sightIn reads the sight the visibility modes of the actor and of the token
// it authenticated with leave it, through tx. Both modes apply, so a token
// never sees a task its agent's mode hides. It is nil while the flag is off
// and when every mode is grant, and the flag's state comes with it. The
// definitions are written down in openspec/changes/agent-visibility/design.md.
func (l *Local) sightIn(ctx context.Context, tx store.Tx, actor *core.Actor) (*core.Sight, bool, error) {
	return l.sightWith(ctx, tx, actor, presentedBy(tx, actor))
}

// sightWith is sightIn with the presented token read through tok.
func (l *Local) sightWith(ctx context.Context, tx store.Tx, actor *core.Actor, tok *presented) (*core.Sight, bool, error) {
	if actor == nil || actor.Kind == core.ActorSystem || actor.TenantID == "" {
		return nil, false, nil
	}
	on, err := l.featureOn(ctx, tx, core.FeatureAgentVisibility)
	if err != nil || !on {
		return nil, false, err
	}
	own, err := tx.ActorVisibility(ctx, actor.ID)
	if err != nil {
		return nil, true, err
	}
	modes := []core.VisibilityMode{own}
	if actor.TokenID != "" {
		token, err := tok.token(ctx)
		if err != nil {
			return nil, true, err
		}
		if token != nil {
			modes = append(modes, token.Visibility.Or())
		}
	}
	return core.NewSight(actor.TenantID, actor.ID, modes...), true, nil
}

// sightKeeps answers, for each task id, whether the sight admits it, reading
// the facts of all of them at once. Every id is admitted when the sight
// narrows nothing; an id the store does not know is not.
func sightKeeps(ctx context.Context, tx store.Tx, sight *core.Sight, ids []string) (func(string) bool, error) {
	if !sight.Narrowed() || len(ids) == 0 {
		return func(string) bool { return true }, nil
	}
	facts, err := tx.TaskFacts(ctx, ids)
	if err != nil {
		return nil, err
	}
	return func(id string) bool {
		f, ok := facts[id]
		return ok && sight.Admits(f)
	}, nil
}

// factsOf reads what a visibility mode decides a task by, now.
func (l *Local) factsOf(task *core.Task) *core.SightFacts {
	f := core.FactsOf(task, l.clock.Now())
	return &f
}

// eventsInSight answers, for each of a batch of events, whether the actor's
// sight admits the task it is about, judged by the task as it stands now.
// An event about no task is decided as before.
func (l *Local) eventsInSight(ctx context.Context, actor *core.Actor, events []core.Event) (func(core.Event) bool, error) {
	if !actor.Sight.Narrowed() {
		return func(core.Event) bool { return true }, nil
	}
	var ids []string
	for _, e := range events {
		if e.TaskID != "" {
			ids = append(ids, e.TaskID)
		}
	}
	keeps := func(string) bool { return true }
	if len(ids) > 0 {
		if err := l.store.View(ctx, core.TenantScope{TenantID: actor.TenantID}, func(tx store.Tx) error {
			var err error
			keeps, err = sightKeeps(ctx, tx, actor.Sight, ids)
			return err
		}); err != nil {
			return nil, err
		}
	}
	return func(e core.Event) bool { return e.TaskID == "" || keeps(e.TaskID) }, nil
}

// Audit action and event for an agent's visibility mode, on the actor
// subject like the agent's other changes.
const (
	auditAgentVisibility                       = "agent.visibility"
	eventAgentVisibilityChanged core.EventType = "agent.visibility_changed"
)

// visibilityOnFor refuses a visibility mode other than grant while the
// tenant has agent visibility off.
func visibilityOnFor(actor *core.Actor, mode core.VisibilityMode, field string) error {
	if mode.Or() == core.VisibilityGrant || actor != nil && actor.SightOn {
		return nil
	}
	return core.Invalid("visibility modes are off for this tenant; turn on the %s feature flag first",
		core.FeatureAgentVisibility).WithDetail(core.DetailField, field)
}

// SetAgentVisibility holds an agent to a visibility mode; see core.Service.
func (l *Local) SetAgentVisibility(ctx context.Context, ref string, in core.SetAgentVisibilityInput) (*core.Actor, error) {
	actor, err := l.caller(ctx)
	if err != nil {
		return nil, err
	}
	if err := l.policy.CanCreateAgent(actor); err != nil {
		noteDenied(ctx, actor, err)
		return nil, err
	}
	if err := in.Validate(); err != nil {
		return nil, err
	}
	if !actor.SightOn {
		return nil, core.Invalid("visibility modes are off for this tenant; turn on the %s feature flag first",
			core.FeatureAgentVisibility).WithDetail(core.DetailField, "visibility")
	}
	if err := l.requireFactor(ctx, actor); err != nil {
		return nil, err
	}
	var out *core.Actor
	err = l.write(ctx, actor, func(m *mutation) error {
		agent, err := lookupActor(ctx, m.tx, ref)
		if err != nil {
			return err
		}
		if agent.Kind != core.ActorAgent || agent.Handle == core.SCIMAgentHandle {
			return core.Invalid("%s is not an agent; a person's tokens carry a visibility mode of their own", agent.Handle).
				WithDetail(core.DetailField, "actor")
		}
		if err := mayChangeAgentMode(actor, agent); err != nil {
			noteDenied(ctx, actor, err)
			return err
		}
		was, err := m.tx.ActorVisibility(ctx, agent.ID)
		if err != nil {
			return err
		}
		mode := in.Visibility.Or()
		if err := m.tx.SetActorVisibility(ctx, agent.ID, mode); err != nil {
			return err
		}
		out = actorNaming(agent)
		out.Visibility = shownMode(mode)
		before := actorNaming(agent)
		before.Visibility = shownMode(was)
		return m.Record(auditAgentVisibility, eventAgentVisibilityChanged, subjectActor, agent.ID, "", before, out,
			map[string]any{"handle": agent.Handle, "visibility": string(mode), "previous_visibility": string(was.Or())})
	})
	if err != nil {
		return nil, err
	}
	l.access.forget()
	return out, nil
}

// mayChangeAgentMode lets an agent's owner and a tenant admin change its
// mode, past the coarse check that the caller may hold agents at all. An
// agent never changes its own.
func mayChangeAgentMode(caller, agent *core.Actor) error {
	if caller.HasScope(core.ScopeTenantAdmin) || agent.OwnerID != "" && caller.ID == agent.OwnerID {
		return nil
	}
	return core.Forbidden("only %s's owner or a tenant admin may change its visibility mode", agent.Handle).
		WithDetail(core.DetailField, "actor")
}

// shownMode is a mode as an answer carries it: empty for grant, which is
// what every agent without one has.
func shownMode(mode core.VisibilityMode) core.VisibilityMode {
	if mode.Or() == core.VisibilityGrant {
		return ""
	}
	return mode
}

// mintableMode refuses a token mode wider than the minting token's own: a
// token held to a mode mints only tokens held to the same one, so a narrowed
// credential cannot hand out a wider one for its actor.
func mintableMode(ctx context.Context, tx store.Tx, caller *core.Actor, want core.VisibilityMode) error {
	if caller.TokenID == "" {
		return nil
	}
	own, err := tx.TokenVisibility(ctx, caller.TokenID)
	if err != nil || own.Or() == core.VisibilityGrant || own == want.Or() {
		return err
	}
	return core.Forbidden("this token is held to the %s visibility mode and mints only tokens held to it", own).
		WithDetail(core.DetailField, "visibility")
}

// blankTokenModes leaves token modes out while agent visibility is off.
func blankTokenModes(actor *core.Actor, tokens []core.APIToken) {
	for i := range tokens {
		if actor == nil || !actor.SightOn {
			tokens[i].Visibility = ""
		} else {
			tokens[i].Visibility = shownMode(tokens[i].Visibility)
		}
	}
}

// agentModeOf fills an agent's own visibility mode into an answer about it,
// while the tenant has agent visibility on.
func agentModeOf(ctx context.Context, tx store.Tx, l *Local, out *core.Actor) error {
	if out.Kind != core.ActorAgent {
		return nil
	}
	on, err := l.featureOn(ctx, tx, core.FeatureAgentVisibility)
	if err != nil || !on {
		return err
	}
	mode, err := tx.ActorVisibility(ctx, out.ID)
	out.Visibility = shownMode(mode)
	return err
}
