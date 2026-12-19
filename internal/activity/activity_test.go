// SPDX-License-Identifier: AGPL-3.0-or-later

package activity_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/activity"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/i18n"
)

// directory answers the reads a page makes from fixed records, and refuses
// the admin-only ones the way the service does for a member.
type directory struct {
	tasks  map[string]*core.Task
	actors map[string]*core.Actor
	admin  bool
	calls  map[string]int
}

func (d *directory) GetTask(_ context.Context, ref core.TaskRef) (*core.Task, error) {
	d.calls["GetTask"]++
	if t, ok := d.tasks[ref.ID]; ok {
		return t, nil
	}
	return nil, core.NotFound("task %q", ref.ID)
}

func (d *directory) GetActor(_ context.Context, id string) (*core.Actor, error) {
	d.calls["GetActor"]++
	if a, ok := d.actors[id]; ok {
		return a, nil
	}
	return nil, core.NotFound("actor %q", id)
}

func (d *directory) ListWorkflows(context.Context) ([]core.Workflow, error) {
	d.calls["ListWorkflows"]++
	return []core.Workflow{{ID: "wf1", Key: "kanban", Name: "Kanban"}}, nil
}

func (d *directory) GetTenant(context.Context, string) (*core.Tenant, error) {
	d.calls["GetTenant"]++
	if !d.admin {
		return nil, core.Forbidden("tenant admin only")
	}
	return &core.Tenant{Name: "Acme"}, nil
}

func (d *directory) ListUsers(context.Context, core.UserFilter) ([]core.User, string, error) {
	d.calls["ListUsers"]++
	if !d.admin {
		return nil, "", core.Forbidden("tenant admin only")
	}
	return []core.User{{ID: "u1", Email: "raj@example.com"}}, "", nil
}

func newDirectory(admin bool) *directory {
	return &directory{
		tasks: map[string]*core.Task{"t1": {ID: "t1", Ref: "infra-5", ProjectID: "p1"}},
		actors: map[string]*core.Actor{
			"a1": {ID: "a1", Handle: "raj", Kind: core.ActorUser, AvatarImage: "d1"},
			"a2": {ID: "a2", Handle: "scout", Kind: core.ActorAgent},
		},
		admin: admin, calls: map[string]int{},
	}
}

var projects = []core.Project{{ID: "p1", Key: "infra", Name: "Infrastructure", Color: "blue"}}

func snapshot(t *testing.T, v any) json.RawMessage {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestSubjectNamesEveryKindItCanLookUp(t *testing.T) {
	t.Parallel()
	comment := snapshot(t, map[string]string{"task_id": "t1"})
	for _, tc := range []struct {
		name  string
		admin bool
		entry core.AuditEntry
		want  activity.Subject
	}{
		{"task", false, core.AuditEntry{SubjectType: "task", SubjectID: "t1"},
			activity.Subject{Label: "INFRA-5", Ref: "INFRA-5", Link: "/tasks/infra-5", ProjectID: "p1"}},
		{"comment by column", false, core.AuditEntry{SubjectType: "comment", SubjectID: "c1", TaskID: "t1"},
			activity.Subject{Label: "a comment on INFRA-5", Ref: "INFRA-5", Link: "/tasks/infra-5#comment-c1", ProjectID: "p1"}},
		{"artifact by snapshot", false, core.AuditEntry{SubjectType: "artifact", SubjectID: "f1", Before: comment},
			activity.Subject{Label: "an artifact on INFRA-5", Ref: "INFRA-5", Link: "/tasks/infra-5#artifact-f1", ProjectID: "p1"}},
		{"hidden task", false, core.AuditEntry{SubjectType: "task", SubjectID: "t9"}, activity.Subject{Label: "a task"}},
		{"project", false, core.AuditEntry{SubjectType: "project", SubjectID: "p1"},
			activity.Subject{Label: "the project Infrastructure", Link: "/projects/infra", ProjectID: "p1"}},
		{"workflow", false, core.AuditEntry{SubjectType: "workflow", SubjectID: "wf1"},
			activity.Subject{Label: "the workflow Kanban", Link: "/workflows/kanban"}},
		{"tenant for an admin", true, core.AuditEntry{SubjectType: "tenant"},
			activity.Subject{Label: "the tenant Acme", Link: "/admin/tenant"}},
		{"tenant for a member", false, core.AuditEntry{SubjectType: "tenant"}, activity.Subject{Label: "the tenant"}},
		{"user for an admin", true, core.AuditEntry{SubjectType: "user", SubjectID: "u1"},
			activity.Subject{Label: "the user raj@example.com", Link: "/admin/users#user-u1"}},
		{"user for a member", false, core.AuditEntry{SubjectType: "user", SubjectID: "u1"}, activity.Subject{Label: "a user"}},
		{"session", false, core.AuditEntry{SubjectType: "session", SubjectID: "a1"},
			activity.Subject{Label: "raj", Link: "/activity?actor=a1"}},
		{"webhook", false, core.AuditEntry{SubjectType: "webhook", SubjectID: "w1"}, activity.Subject{Label: "a webhook"}},
		{"unknown kind", false, core.AuditEntry{SubjectType: "spaceship"}, activity.Subject{Label: "a record"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			page := activity.NewPage(context.Background(), newDirectory(tc.admin), projects, []core.AuditEntry{tc.entry})
			if got := page.Subject(tc.entry); got != tc.want {
				t.Errorf("Subject = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestAPageLooksEachThingUpOnce(t *testing.T) {
	t.Parallel()
	d := newDirectory(true)
	var entries []core.AuditEntry
	for range 5 {
		entries = append(entries,
			core.AuditEntry{ActorID: "a1", SubjectType: "task", SubjectID: "t1"},
			core.AuditEntry{ActorID: "a1", SubjectType: "workflow", SubjectID: "wf1"},
			core.AuditEntry{ActorID: "a2", SubjectType: "user", SubjectID: "u1"})
	}
	page := activity.NewPage(context.Background(), d, projects, entries)
	for _, e := range entries {
		page.Display(e)
	}
	for method, want := range map[string]int{"GetTask": 1, "GetActor": 2, "ListWorkflows": 1, "ListUsers": 1, "GetTenant": 0} {
		if d.calls[method] != want {
			t.Errorf("%s called %d times, want %d", method, d.calls[method], want)
		}
	}
}

func TestDisplayReadsAsTheScreenDoes(t *testing.T) {
	t.Parallel()
	entry := core.AuditEntry{ActorID: "a1", Action: "task.update", SubjectType: "task", SubjectID: "t1",
		Before: snapshot(t, map[string]any{"title": "a", "version": 1}),
		After:  snapshot(t, map[string]any{"title": "b", "version": 2})}
	page := activity.NewPage(context.Background(), newDirectory(false), projects, []core.AuditEntry{entry})
	got := page.Display(entry)
	if got.Summary != "raj updated the title on INFRA-5" || got.Verb != "update" || got.KindLabel != "Tasks" {
		t.Errorf("display = %+v", got)
	}
	if got.Project == nil || *got.Project != (core.AuditProject{ID: "p1", Key: "infra", Name: "Infrastructure", Color: "blue"}) {
		t.Errorf("project = %+v", got.Project)
	}
	if got.Task == nil || *got.Task != (core.AuditTask{ID: "t1", Ref: "INFRA-5"}) {
		t.Errorf("task = %+v", got.Task)
	}
	want := core.AuditActor{ID: "a1", Name: "raj", Handle: "raj", Kind: core.ActorUser, AvatarURL: "/api/v1/actors/a1/avatar?v=d1"}
	if got.Actor == nil || *got.Actor != want {
		t.Errorf("actor = %+v, want %+v", got.Actor, want)
	}
	system := page.Display(core.AuditEntry{Action: "task.lease_expire", SubjectType: "task", SubjectID: "t1"})
	if system.Actor != nil || system.Summary != "The claim on INFRA-5 expired" {
		t.Errorf("a system entry reads %+v", system)
	}
}

func TestSentenceWordsEachShape(t *testing.T) {
	t.Parallel()
	move := func(from, to string) core.AuditEntry {
		return core.AuditEntry{Action: "task.transition",
			Before: json.RawMessage(`{"status":"` + from + `"}`), After: json.RawMessage(`{"status":"` + to + `"}`)}
	}
	upper := strings.ToUpper
	for _, tc := range []struct {
		hops []core.AuditEntry
		want string
	}{
		{[]core.AuditEntry{move("todo", "doing"), move("doing", "done")}, "raj moved X from TODO to DONE (2 steps)"},
		{[]core.AuditEntry{{Action: "user.login"}}, "raj signed in"},
		{[]core.AuditEntry{{Action: "member.add"}}, "raj added X to the tenant"},
		{[]core.AuditEntry{{Action: "webhook.put"}}, "raj changed X"},
		{[]core.AuditEntry{{Action: "domain.remove"}}, "raj deleted X"},
		{[]core.AuditEntry{{Action: "token.create"}}, "raj created X"},
		{[]core.AuditEntry{{Action: "task.create"}}, "raj created X"},
		{[]core.AuditEntry{{Action: "task.delete"}}, "raj deleted X"},
		{[]core.AuditEntry{{Action: "task.restore"}}, "raj restored X"},
		{[]core.AuditEntry{{Action: "task.claim"}}, "raj claimed X"},
		{[]core.AuditEntry{{Action: "task.release"}}, "raj released the claim on X"},
		{[]core.AuditEntry{{Action: "task.lease_renew"}}, "raj renewed the claim on X"},
		{[]core.AuditEntry{{Action: "task.reclaim"}}, "raj reclaimed the lease on X"},
		{[]core.AuditEntry{{Action: "user.logout"}}, "raj signed out"},
		{[]core.AuditEntry{{Action: "member.remove"}}, "raj removed X from the tenant"},
		{[]core.AuditEntry{{Action: "task.update"}}, "raj updated X"},
	} {
		if got := activity.Sentence(i18n.English, "raj", "X", false, tc.hops, nil, upper); got != tc.want {
			t.Errorf("Sentence = %q, want %q", got, tc.want)
		}
	}
}

func TestAvatarURLIsAbsentWithoutAPicture(t *testing.T) {
	t.Parallel()
	if got := activity.AvatarURL("a1", ""); got != "" {
		t.Errorf("AvatarURL without a digest = %q", got)
	}
}

func TestAPageKeepsOnlyTheActorsItCouldRead(t *testing.T) {
	t.Parallel()
	entries := []core.AuditEntry{{ActorID: "a1", SubjectType: "task", SubjectID: "t1"}, {ActorID: "ghost"}}
	page := activity.NewPage(context.Background(), newDirectory(false), projects, entries, "a2")
	actors := page.Actors()
	if len(actors) != 2 || actors["a1"] == nil || actors["a2"] == nil {
		t.Errorf("actors = %v, want a1 and a2 and not the unknown one", actors)
	}
	if got := page.AuditActor("ghost"); got == nil || got.Name != core.FriendlyName("ghost") || got.Handle != "" {
		t.Errorf("an actor the reader could not find reads %+v, want its generated name and no handle", got)
	}
	if page.ActorLabel("") != "" || page.AuditActor("") != nil {
		t.Error("no actor at all is named")
	}
}

func TestChangedFieldsReadEitherSnapshot(t *testing.T) {
	t.Parallel()
	e := core.AuditEntry{Before: json.RawMessage(`{"title":"a","gone":1}`), After: json.RawMessage(`{"title":"b","new":2}`)}
	if got := strings.Join(activity.ChangedFields(e), ","); got != "gone,new,title" {
		t.Errorf("ChangedFields = %s", got)
	}
	if len(activity.DecodeSnapshot(json.RawMessage(`not json`))) != 0 {
		t.Error("an unreadable snapshot decodes to something")
	}
}
