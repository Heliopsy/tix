// SPDX-License-Identifier: AGPL-3.0-or-later

package httpapi

import (
	"context"

	"github.com/heliopsy/tix/internal/core"
)

// TaskFactsReader reads what a visibility mode decides each task by, for the
// connections a mode narrows.
type TaskFactsReader interface {
	TaskFacts(ctx context.Context, tenantID string, taskIDs []string) (map[string]core.SightFacts, error)
}

// readFacts reads the facts of the tasks the events are about through r, when
// r can read them, and nothing when there is no such task. A failed read
// answers no facts, which keeps every task event from a narrowed connection.
func readFacts(ctx context.Context, r any, tenantID string, events []core.Event) map[string]core.SightFacts {
	reader, ok := r.(TaskFactsReader)
	if !ok {
		return nil
	}
	var ids []string
	for _, e := range events {
		if e.TaskID != "" {
			ids = append(ids, e.TaskID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	facts, err := reader.TaskFacts(ctx, tenantID, ids)
	if err != nil {
		return nil
	}
	return facts
}

// inSight reports whether the connection's visibility modes let it see the
// task an event is about, judged by the task as it stands now. An event
// about no task, and any event for a connection no mode narrows, passes.
func inSight(a *core.Actor, e core.Event, facts map[string]core.SightFacts) bool {
	if !a.Sight.Narrowed() || e.TaskID == "" {
		return true
	}
	f, ok := facts[e.TaskID]
	return ok && a.Sight.Admits(f)
}

// narrowedFor reports whether any connection a visibility mode narrows may
// receive e, so its task's facts are worth reading.
func narrowedFor(conns []*wsConn, e core.Event) bool {
	if e.TaskID == "" {
		return false
	}
	for _, c := range conns {
		if c.actor.Sight.Narrowed() && c.entitled(e) {
			return true
		}
	}
	return false
}
