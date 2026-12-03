// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"

	"github.com/heliopsy/tix/internal/authz"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// hideUnreadableDependencies drops from each task's DependsOn and WaitingOn
// the tasks the caller may not read, as ListDependencies does with its edges.
// Blocked stays as read: an open dependency the caller cannot see still holds
// the task, and saying so names nothing, the way a refused move counts such
// dependencies without naming them. It costs one read for the whole batch and
// one policy check per project, and nothing for a caller who reads every
// project.
func (l *Local) hideUnreadableDependencies(ctx context.Context, tasks ...*core.Task) error {
	actor, err := core.RequireActor(ctx)
	if err != nil || l.policy.ReadsEveryProject(actor) {
		return err
	}
	var ids []string
	for _, t := range tasks {
		if t != nil {
			ids = append(ids, t.DependsOn...)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	var homes map[string]store.TaskHome
	if err := l.read(ctx, actor, func(tx store.Tx) error {
		homes, err = tx.TaskHomes(ctx, ids)
		return err
	}); err != nil {
		return err
	}
	readable := map[string]bool{}
	visible := map[string]bool{}
	for _, home := range homes {
		can, known := readable[home.ProjectID]
		if !known {
			can = l.policy.Allowed(actor, authz.ActionTaskRead,
				authz.Resource{TenantID: actor.TenantID, ProjectID: home.ProjectID})
			readable[home.ProjectID] = can
		}
		if can {
			visible[home.Ref] = true
		}
	}
	for _, t := range tasks {
		if t == nil {
			continue
		}
		t.DependsOn = keep(t.DependsOn, func(id string) bool {
			home, ok := homes[id]
			return ok && readable[home.ProjectID]
		})
		t.WaitingOn = keep(t.WaitingOn, func(ref string) bool { return visible[ref] })
	}
	return nil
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
