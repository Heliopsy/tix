// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// farEnd is a payload field naming a record other than the event's subject,
// with the fields that describe that record and go with it.
type farEnd struct {
	key     string
	comment bool
	along   []string
}

// farEnds lists the payload fields of e that name another task, or a comment
// on one. A dependency event names the task depended on, a move names where
// the task went, and a copy names what it was copied from.
func farEnds(e core.Event) []farEnd {
	_, removed := e.Payload["removed"]
	_, moved := e.Payload["from_ref"]
	_, copied := e.Payload["copied_from"]
	switch {
	case e.Type == core.EventDependencyAdded, e.Type == core.EventTaskUpdated && removed:
		return []farEnd{{key: "depends_on"}}
	case e.Type == core.EventTaskUpdated && moved:
		return []farEnd{{key: "ref", along: []string{"project"}}}
	case e.Type == core.EventTaskCreated && copied:
		return []farEnd{{key: "copied_from"}}
	case e.Type == core.EventCommentAdded && copied:
		return []farEnd{{key: "copied_from", comment: true}}
	}
	return nil
}

// EventConfined reports whether a subscriber may be shown less of e than is
// stored: it is confined to one project and e names a second task.
func EventConfined(a *core.Actor, e core.Event) bool {
	return a != nil && !a.ReadsEveryProject() && len(farEnds(e)) > 0
}

// EventHome is where a task an event names lives, and how sensitive it is.
type EventHome struct {
	ProjectID string
	Level     core.AccessLevel
}

// EventHomes resolves the project of every task, or task of a comment, the
// events name beyond their subjects, keyed by the reference or ID as the
// payload carries it. A name that resolves to nothing is left out, so the
// field naming it is removed. Each distinct name is read once, and the
// comments' tasks in one batch.
func EventHomes(ctx context.Context, tx store.Tx, events []core.Event) (map[string]EventHome, error) {
	homes := map[string]EventHome{}
	commentTask := map[string]string{}
	for _, e := range events {
		for _, end := range farEnds(e) {
			name, _ := e.Payload[end.key].(string)
			if name == "" {
				continue
			}
			if _, done := homes[name]; done {
				continue
			}
			if _, done := commentTask[name]; done {
				continue
			}
			if end.comment {
				c, err := tx.GetComment(ctx, name)
				if err == nil {
					commentTask[name] = c.TaskID
				} else if !core.IsKind(err, core.KindNotFound) {
					return nil, err
				}
				continue
			}
			task, err := taskByRef(ctx, tx, name)
			switch {
			case err == nil:
				homes[name] = EventHome{ProjectID: task.ProjectID, Level: task.Level}
			case !core.IsKind(err, core.KindNotFound) && !core.IsKind(err, core.KindInvalid):
				return nil, err
			}
		}
	}
	if len(commentTask) == 0 {
		return homes, nil
	}
	ids := make([]string, 0, len(commentTask))
	for _, id := range commentTask {
		ids = append(ids, id)
	}
	tasks, err := tx.TaskHomes(ctx, ids)
	if err != nil {
		return nil, err
	}
	for comment, taskID := range commentTask {
		if home, ok := tasks[taskID]; ok {
			homes[comment] = EventHome{ProjectID: home.ProjectID, Level: home.Level}
		}
	}
	return homes, nil
}

// ConfineEvent returns e as a subscriber may see it: without the payload
// fields naming a task in a project whose events it does not receive. The
// event itself is kept, so the history of the task it can read still says
// what happened, just not to what. e is never modified, since one event is
// shared by every connection it fans out to.
func ConfineEvent(a *core.Actor, e core.Event, homes map[string]EventHome) core.Event {
	if !EventConfined(a, e) {
		return e
	}
	var payload map[string]any
	for _, end := range farEnds(e) {
		name, ok := e.Payload[end.key]
		if !ok {
			continue
		}
		if s, _ := name.(string); s != "" {
			if home, found := homes[s]; found && !a.HidesTask(home.ProjectID, home.Level) {
				continue
			}
		}
		if payload == nil {
			payload = make(map[string]any, len(e.Payload))
			for k, v := range e.Payload {
				payload[k] = v
			}
		}
		delete(payload, end.key)
		for _, k := range end.along {
			delete(payload, k)
		}
	}
	if payload != nil {
		e.Payload = payload
	}
	return e
}

// confineEvents applies ConfineEvent to a batch with one read for all of it,
// and costs nothing when no event in it names a second task.
func (l *Local) confineEvents(ctx context.Context, actor *core.Actor, events []core.Event) error {
	var named []core.Event
	for _, e := range events {
		if EventConfined(actor, e) {
			named = append(named, e)
		}
	}
	if len(named) == 0 {
		return nil
	}
	var homes map[string]EventHome
	if err := l.read(ctx, actor, func(tx store.Tx) error {
		var err error
		homes, err = EventHomes(ctx, tx, named)
		return err
	}); err != nil {
		return err
	}
	for i := range events {
		events[i] = ConfineEvent(actor, events[i], homes)
	}
	return nil
}

// confineOne confines a single live event, removing every far-end field when
// they cannot be resolved: a stream that cannot look is told less, not more.
func (l *Local) confineOne(ctx context.Context, actor *core.Actor, e core.Event) core.Event {
	if !EventConfined(actor, e) {
		return e
	}
	one := []core.Event{e}
	if err := l.confineEvents(ctx, actor, one); err != nil {
		return ConfineEvent(actor, e, nil)
	}
	return one[0]
}
