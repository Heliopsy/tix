// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/heliopsy/tix/internal/core"
)

// eventScopeFixture is the dependency fixture plus every kind of event that
// names a second task: a dependency added and removed across projects and
// inside one, a task copied in from secret with its comment, and a fin task
// moved out to secret. since is the cursor before all of it.
type eventScopeFixture struct {
	depScopeFixture
	since          int64
	copied, leaver *core.Task
	movedRef       string
	secretComment  string
}

func newEventScopeFixture(t *testing.T) eventScopeFixture {
	t.Helper()
	f := eventScopeFixture{depScopeFixture: newDepScopeFixture(t)}
	l, ctx := f.l, f.ctx
	page, err := l.PollEvents(ctx, core.EventPollInput{})
	if err != nil {
		t.Fatalf("PollEvents: %v", err)
	}
	f.since = page.NextSeq
	f.leaver = mustCreateTask(t, l, ctx, core.CreateTaskInput{Title: "leaver", ProjectRef: "fin"})
	comment, err := l.AddComment(ctx, core.TaskRef{ID: f.hidden.ID}, "a secret comment")
	if err != nil {
		t.Fatalf("AddComment: %v", err)
	}
	f.secretComment = comment.ID
	if err := l.RemoveDependency(ctx, core.TaskRef{ID: f.waiter.ID}, core.TaskRef{ID: f.hidden.ID}); err != nil {
		t.Fatalf("RemoveDependency: %v", err)
	}
	if err := l.AddDependency(ctx, core.TaskRef{ID: f.waiter.ID}, core.TaskRef{ID: f.hidden.ID}); err != nil {
		t.Fatalf("AddDependency across projects: %v", err)
	}
	if err := l.AddDependency(ctx, core.TaskRef{ID: f.leaver.ID}, core.TaskRef{ID: f.seen.ID}); err != nil {
		t.Fatalf("AddDependency inside fin: %v", err)
	}
	if f.copied, err = l.CopyTask(ctx, core.TaskRef{ID: f.hidden.ID},
		core.CopyTaskInput{ProjectRef: "fin", WithComments: true}); err != nil {
		t.Fatalf("CopyTask: %v", err)
	}
	moved, err := l.MoveTask(ctx, core.TaskRef{ID: f.leaver.ID}, core.MoveTaskInput{ProjectRef: "secret"})
	if err != nil {
		t.Fatalf("MoveTask: %v", err)
	}
	f.movedRef = moved.Task.Ref
	return f
}

// secrets are the strings no event delivered to a fin-pinned subscriber may carry.
func (f eventScopeFixture) secrets() []string {
	return []string{f.hidden.Ref, f.hidden.ID, f.movedRef, f.secretComment}
}

// wantConfined fails unless events name nothing outside fin, while still
// telling fin's own tasks what happened to them.
func (f eventScopeFixture) wantConfined(t *testing.T, how string, events []core.Event) {
	t.Helper()
	raw, err := json.Marshal(events)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range f.secrets() {
		if strings.Contains(string(raw), secret) {
			t.Errorf("%s: a fin-pinned subscriber is told %s: %s", how, secret, raw)
		}
	}
	var added, removed, inside, copied, moved bool
	for _, e := range events {
		switch {
		case e.Type == core.EventDependencyAdded && e.SubjectID == f.waiter.ID:
			added = true
		case e.Type == core.EventDependencyAdded && e.SubjectID == f.leaver.ID:
			inside = e.Payload["depends_on"] == f.seen.Ref
		case e.Type == core.EventTaskUpdated && e.SubjectID == f.waiter.ID && e.Payload["removed"] == true:
			removed = true
		case e.Type == core.EventTaskCreated && e.SubjectID == f.copied.ID:
			copied = true
		case e.Type == core.EventTaskUpdated && e.SubjectID == f.leaver.ID && e.Payload["from_ref"] != nil:
			moved = e.Payload["from_project"] == "fin"
		}
	}
	for what, ok := range map[string]bool{
		"the cross-project dependency.added": added, "the removed dependency": removed,
		"the dependency inside fin, naming fin's task": inside, "the copy": copied, "the move out of fin": moved,
	} {
		if !ok {
			t.Errorf("%s: %s is not delivered", how, what)
		}
	}
}

func TestAPinnedPollNamesNoTaskOutsideItsProject(t *testing.T) {
	f := newEventScopeFixture(t)

	page, err := f.l.PollEvents(f.pinned, core.EventPollInput{SinceSeq: f.since})
	if err != nil {
		t.Fatalf("PollEvents pinned: %v", err)
	}
	f.wantConfined(t, "poll", page.Events)

	full, err := f.l.PollEvents(f.ctx, core.EventPollInput{SinceSeq: f.since, ProjectIDs: []string{f.waiter.ProjectID}})
	if err != nil {
		t.Fatalf("PollEvents unpinned: %v", err)
	}
	raw, _ := json.Marshal(full.Events)
	for _, secret := range []string{f.hidden.Ref, f.movedRef, f.secretComment} {
		if !strings.Contains(string(raw), secret) {
			t.Errorf("an unpinned subscriber is not told %s: %s", secret, raw)
		}
	}
}

func TestAPinnedSubscriptionNamesNoTaskOutsideItsProject(t *testing.T) {
	f := newEventScopeFixture(t)
	ctx, cancel := context.WithTimeout(f.pinned, 10*time.Second)
	defer cancel()

	src, err := f.l.Subscribe(ctx, core.EventFilter{SinceSeq: f.since})
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}
	var got []core.Event
	for e := range src {
		got = append(got, e)
		if e.SubjectID == f.leaver.ID && e.Payload["from_ref"] != nil {
			break
		}
	}
	f.wantConfined(t, "subscribe", got)
}

// Confining an event fans one value out to many connections, so it must
// never write into the payload it was given.
func TestConfineEventLeavesTheSharedPayloadAlone(t *testing.T) {
	pinned := &core.Actor{TenantID: "t", ProjectID: "fin"}
	e := core.Event{Type: core.EventDependencyAdded, ProjectID: "fin",
		Payload: map[string]any{"ref": "fin-1", "depends_on": "secret-1"}}
	got := ConfineEvent(pinned, e, map[string]EventHome{"secret-1": {ProjectID: "secret"}})
	if _, ok := got.Payload["depends_on"]; ok {
		t.Errorf("confined payload = %v, want no depends_on", got.Payload)
	}
	if e.Payload["depends_on"] != "secret-1" {
		t.Errorf("the original payload lost depends_on: %v", e.Payload)
	}
	if got := ConfineEvent(pinned, e, nil); got.Payload["depends_on"] != nil {
		t.Errorf("an unresolved reference is kept: %v", got.Payload)
	}
	if got := ConfineEvent(&core.Actor{TenantID: "t"}, e, nil); got.Payload["depends_on"] != "secret-1" {
		t.Errorf("an unpinned subscriber lost depends_on: %v", got.Payload)
	}
}
