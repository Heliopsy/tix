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
// and when every mode is grant. The definitions are written down in
// openspec/changes/agent-visibility/design.md.
func (l *Local) sightIn(ctx context.Context, tx store.Tx, actor *core.Actor) (*core.Sight, error) {
	if actor == nil || actor.Kind == core.ActorSystem || actor.TenantID == "" {
		return nil, nil
	}
	on, err := l.featureOn(ctx, tx, core.FeatureAgentVisibility)
	if err != nil || !on {
		return nil, err
	}
	own, err := tx.ActorVisibility(ctx, actor.ID)
	if err != nil {
		return nil, err
	}
	modes := []core.VisibilityMode{own}
	if actor.TokenID != "" {
		token, err := tx.TokenVisibility(ctx, actor.TokenID)
		if err != nil {
			return nil, err
		}
		modes = append(modes, token)
	}
	return core.NewSight(actor.TenantID, actor.ID, modes...), nil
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
