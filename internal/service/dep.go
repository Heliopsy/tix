// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"strings"

	"github.com/heliopsy/tix/internal/authz"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// AddDependency records that one task waits for another to finish.
func (l *Local) AddDependency(ctx context.Context, ref, dependsOn core.TaskRef) error {
	actor, err := l.authorize(ctx, authz.ActionTaskUpdate, authz.Resource{})
	if err != nil {
		return err
	}
	return l.write(ctx, actor, func(m *mutation) error {
		task, err := liveTask(ctx, m.tx, ref)
		if err != nil {
			return err
		}
		if err := l.authorizeTask(ctx, authz.ActionTaskUpdate, task); err != nil {
			return err
		}
		dep, err := liveTask(ctx, m.tx, dependsOn)
		if err != nil {
			return err
		}
		// An edge reaches into the task it points at, so the caller needs the
		// same authority over both ends. Without this a project-pinned token
		// could link its own task to one it cannot read, and learn from the
		// result that the other task exists.
		if err := l.authorizeTask(ctx, authz.ActionTaskUpdate, dep); err != nil {
			return err
		}
		if err := linkDependency(ctx, m.tx, task, dep); err != nil {
			return err
		}
		return m.Record("dependency.add", core.EventDependencyAdded, "task", task.ID, task.ProjectID,
			nil, map[string]any{"task_id": task.ID, "depends_on": dep.ID},
			map[string]any{"ref": task.Ref, "depends_on": dep.Ref})
	})
}

// RemoveDependency drops one dependency edge.
func (l *Local) RemoveDependency(ctx context.Context, ref, dependsOn core.TaskRef) error {
	actor, err := l.authorize(ctx, authz.ActionTaskUpdate, authz.Resource{})
	if err != nil {
		return err
	}
	return l.write(ctx, actor, func(m *mutation) error {
		task, err := liveTask(ctx, m.tx, ref)
		if err != nil {
			return err
		}
		if err := l.authorizeTask(ctx, authz.ActionTaskUpdate, task); err != nil {
			return err
		}
		dep, err := m.tx.GetTask(ctx, dependsOn)
		if err != nil {
			return err
		}
		if err := l.authorizeTask(ctx, authz.ActionTaskUpdate, dep); err != nil {
			return err
		}
		if err := m.tx.RemoveDependency(ctx, task.ID, dep.ID); err != nil {
			if core.IsKind(err, core.KindNotFound) {
				return core.NotFound("task %q does not depend on %q", task.Ref, dep.Ref)
			}
			return err
		}
		return m.Record("dependency.remove", core.EventTaskUpdated, "task", task.ID, task.ProjectID,
			map[string]any{"task_id": task.ID, "depends_on": dep.ID}, nil,
			map[string]any{"ref": task.Ref, "depends_on": dep.Ref, "removed": true})
	})
}

// ListDependencies returns the edges leaving a task.
func (l *Local) ListDependencies(ctx context.Context, ref core.TaskRef) ([]core.Dependency, error) {
	actor, err := l.authorize(ctx, authz.ActionTaskRead, authz.Resource{})
	if err != nil {
		return nil, err
	}
	var out []core.Dependency
	err = l.read(ctx, actor, func(tx store.Tx) error {
		task, err := liveTask(ctx, tx, ref)
		if err != nil {
			return err
		}
		if err := l.authorizeTask(ctx, authz.ActionTaskRead, task); err != nil {
			return err
		}
		edges, err := tx.ListDependencies(ctx, task.ID)
		if err != nil {
			return err
		}
		// An edge names a task at its far end, so listing them discloses refs.
		// A caller confined to one project sees only the edges it may read,
		// rather than learning the refs of tasks in projects it cannot reach.
		out = out[:0]
		for _, edge := range edges {
			other, err := tx.GetTask(ctx, core.TaskRef{ID: edge.DependsOn})
			if err != nil {
				continue
			}
			if l.authorizeTask(ctx, authz.ActionTaskRead, other) != nil {
				continue
			}
			edge.Ref, edge.DependsOnRef = task.Ref, other.Ref
			edge.DependsOnTitle, edge.DependsOnStatus = other.Title, other.Status
			edge.DependsOnOpen = other.CompletedAt == nil && !other.Deleted()
			out = append(out, edge)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// openDependencies names the tasks a task depends on that are neither
// finished nor deleted, leaving out those the caller may not read, as
// ListDependencies does.
func (l *Local) openDependencies(ctx context.Context, tx store.Tx, taskID string) ([]core.OpenDependency, error) {
	open, _, err := l.openDependencyCount(ctx, tx, taskID)
	return open, err
}

// openDependencyCount is openDependencies together with how many more open
// dependencies the caller may not read: those still count, unnamed.
func (l *Local) openDependencyCount(ctx context.Context, tx store.Tx, taskID string) ([]core.OpenDependency, int, error) {
	edges, err := tx.ListDependencies(ctx, taskID)
	if err != nil {
		return nil, 0, err
	}
	var out []core.OpenDependency
	unseen := 0
	for _, edge := range edges {
		other, err := tx.GetTask(ctx, core.TaskRef{ID: edge.DependsOn})
		if err := ignoreNotFound(err); err != nil {
			return nil, 0, err
		}
		if other == nil || other.CompletedAt != nil || other.Deleted() {
			continue
		}
		if l.authorizeTask(ctx, authz.ActionTaskRead, other) != nil {
			unseen++
			continue
		}
		out = append(out, core.OpenDependency{Ref: other.Ref, Title: other.Title, Status: other.Status})
	}
	return out, unseen, nil
}

// requireDependenciesDone refuses a move across an edge that requires the
// task's dependencies to be done while any is still open. It names the ones
// the caller may read and only counts the others.
func (l *Local) requireDependenciesDone(ctx context.Context, tx store.Tx, edge core.Transition, task *core.Task) error {
	if !edge.RequiresDependenciesDone {
		return nil
	}
	open, unseen, err := l.openDependencyCount(ctx, tx, task.ID)
	if err != nil || len(open)+unseen == 0 {
		return err
	}
	refs := make([]string, len(open))
	for i, d := range open {
		refs[i] = d.Ref
	}
	return core.Precondition("cannot move %s to %q: it still waits on %s",
		task.Ref, edge.To, core.WaitingOnList(open, unseen)).WithDetail("waiting_on", refs)
}

// linkDependency adds an edge after refusing a self edge, a repeat and any cycle.
func linkDependency(ctx context.Context, tx store.Tx, task, dep *core.Task) error {
	if task.ID == dep.ID {
		return core.Invalid("a task cannot depend on itself")
	}
	edges, err := tx.ListDependencies(ctx, task.ID)
	if err != nil {
		return err
	}
	for _, edge := range edges {
		if edge.DependsOn == dep.ID {
			return core.Conflict("task %q already depends on %q", task.Ref, dep.Ref)
		}
	}
	cycles, err := tx.DependencyPathExists(ctx, dep.ID, task.ID)
	if err != nil {
		return err
	}
	if cycles {
		path, err := dependencyPath(ctx, tx, dep.ID, task.ID)
		if err != nil {
			return err
		}
		return core.Invalid("task %q already depends on %q (%s), so this edge would close a cycle",
			dep.Ref, task.Ref, path)
	}
	return tx.AddDependency(ctx, &core.Dependency{TaskID: task.ID, DependsOn: dep.ID})
}

// dependencyPath names the shortest chain of dependencies leading from one
// task to another as references joined by "->". The walk stops after
// maxSubtreeSize tasks, answering just the two ends when it finds no chain.
func dependencyPath(ctx context.Context, tx store.Tx, from, to string) (string, error) {
	prev := map[string]string{from: ""}
	queue := []string{from}
	for len(queue) > 0 && len(prev) <= maxSubtreeSize {
		cur := queue[0]
		queue = queue[1:]
		if cur == to {
			break
		}
		edges, err := tx.ListDependencies(ctx, cur)
		if err != nil {
			return "", err
		}
		for _, edge := range edges {
			if _, seen := prev[edge.DependsOn]; !seen {
				prev[edge.DependsOn] = cur
				queue = append(queue, edge.DependsOn)
			}
		}
	}
	ids := []string{to}
	if _, found := prev[to]; found {
		for cur := prev[to]; cur != ""; cur = prev[cur] {
			ids = append(ids, cur)
		}
	} else {
		ids = append(ids, from)
	}
	refs := make([]string, len(ids))
	for i, id := range ids {
		task, err := tx.GetTask(ctx, core.TaskRef{ID: id})
		if err != nil {
			return "", err
		}
		refs[len(ids)-1-i] = task.Ref
	}
	return strings.Join(refs, " -> "), nil
}
