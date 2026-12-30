// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"

	"github.com/heliopsy/tix/internal/authz"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// hideUnreadableNames drops from each task every name of a task the caller
// may not read: the dependencies in DependsOn and WaitingOn, as
// ListDependencies does with its edges, and the parent, copy source and
// recurrence successor, which are left empty as if the task had none.
// Blocked stays as read: an open dependency the caller cannot see still holds
// the task, and saying so names nothing, the way a refused move counts such
// dependencies without naming them. It costs one read for the whole batch and
// one policy check per project, and nothing for a caller who reads every
// project.
func (l *Local) hideUnreadableNames(ctx context.Context, tasks ...*core.Task) error {
	actor, err := l.caller(ctx)
	if err != nil || l.policy.ReadsEveryProject(actor) {
		return err
	}
	var ids []string
	for _, t := range tasks {
		if t == nil {
			continue
		}
		ids = append(ids, t.DependsOn...)
		for _, id := range []string{t.ParentID, t.CopiedFromID, t.RecurrenceNextID} {
			if id != "" {
				ids = append(ids, id)
			}
		}
	}
	if len(ids) == 0 {
		return nil
	}
	var homes map[string]store.TaskHome
	var inSight func(string) bool
	if err := l.read(ctx, actor, func(tx store.Tx) error {
		if homes, err = tx.TaskHomes(ctx, ids); err != nil {
			return err
		}
		inSight, err = sightKeeps(ctx, tx, actor.Sight, ids)
		return err
	}); err != nil {
		return err
	}
	readable := taskReader(l.policy, actor)
	visible := map[string]bool{}
	for id, home := range homes {
		if readable(home.ProjectID, home.Level) && inSight(id) {
			visible[home.Ref] = true
		}
	}
	readableID := func(id string) bool {
		home, ok := homes[id]
		return ok && readable(home.ProjectID, home.Level) && inSight(id)
	}
	named := func(id string) string {
		if id == "" || readableID(id) {
			return id
		}
		return ""
	}
	for _, t := range tasks {
		if t == nil {
			continue
		}
		t.DependsOn = keep(t.DependsOn, readableID)
		t.WaitingOn = keep(t.WaitingOn, func(ref string) bool { return visible[ref] })
		t.ParentID = named(t.ParentID)
		t.CopiedFromID = named(t.CopiedFromID)
		t.RecurrenceNextID = named(t.RecurrenceNextID)
	}
	return nil
}

// readableTree keeps of a tree, the root first and every subtask after its
// parent, the tasks the caller may read whose parent it kept. A subtask in a
// project the caller may not read is left out with everything under it: the
// tree is what the caller can walk to from the root.
func (l *Local) readableTree(ctx context.Context, tree []core.Task) ([]core.Task, error) {
	actor, err := l.caller(ctx)
	if err != nil || l.policy.ReadsEveryProject(actor) || len(tree) == 0 {
		return tree, err
	}
	readable := taskReader(l.policy, actor)
	kept := map[string]bool{tree[0].ID: true}
	out := tree[:1]
	for _, t := range tree[1:] {
		if kept[t.ParentID] && readable(t.ProjectID, t.Level) && actor.Sight.AdmitsTask(&t) {
			kept[t.ID] = true
			out = append(out, t)
		}
	}
	return out, nil
}

// taskReader answers whether the actor may read a task in a project at a
// level, asking the policy once per project and holding the level to the
// actor's ceiling there.
func taskReader(policy authz.Policy, actor *core.Actor) func(projectID string, level core.AccessLevel) bool {
	answers := map[string]bool{}
	return func(projectID string, level core.AccessLevel) bool {
		can, known := answers[projectID]
		if !known {
			can = policy.Allowed(actor, authz.ActionTaskRead,
				authz.Resource{TenantID: actor.TenantID, ProjectID: projectID})
			answers[projectID] = can
		}
		return can && !actor.Levels.Hides(projectID, level)
	}
}

// keep returns the members of list that ok accepts, or nil when none is.
func keep(list []string, ok func(string) bool) []string {
	var out []string
	for _, s := range list {
		if ok(s) {
			out = append(out, s)
		}
	}
	return out
}

// withinPin keeps the tasks in the projects the actor may see: the one it is
// pinned to, less any a grant or a restriction keeps from it.
func withinPin(actor *core.Actor, tasks []core.Task) []core.Task {
	if actor.ReadsEveryProject() {
		return tasks
	}
	var out []core.Task
	for _, t := range tasks {
		if !actor.HidesTask(t.ProjectID, t.Level) {
			out = append(out, t)
		}
	}
	return out
}
