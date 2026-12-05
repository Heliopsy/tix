// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/heliopsy/tix/internal/clock"
	"github.com/heliopsy/tix/internal/core"
)

// pinFixture is a tenant with projects fin and secret, a caller pinned to fin
// and one who is not, and a task in each project.
type pinFixture struct {
	l           *Local
	clk         *clock.Fake
	scope       core.TenantScope
	actor       *core.Actor
	ctx, pinned context.Context
	fin, secret *core.Project
	mine, other *core.Task
}

const pinSecretTitle = "zzpinsecretzz"

func newPinFixture(t *testing.T) pinFixture {
	t.Helper()
	l, clk, scope, actor := newLocal(t)
	f := pinFixture{l: l, clk: clk, scope: scope, actor: actor, ctx: taskContext(actor)}
	f.fin = seedTaskProject(t, l, scope, "fin")
	f.secret = seedTaskProject(t, l, scope, "secret")
	f.mine = mustCreateTask(t, l, f.ctx, core.CreateTaskInput{Title: "mine", ProjectRef: "fin", Tags: []string{"shared"}})
	f.other = mustCreateTask(t, l, f.ctx, core.CreateTaskInput{
		Title: pinSecretTitle, ProjectRef: "secret", Tags: []string{"secret-only"},
	})
	pinned := *actor
	pinned.ProjectID = f.fin.ID
	f.pinned = taskContext(&pinned)
	return f
}

func pinRef(t *testing.T, ref string) core.TaskRef {
	t.Helper()
	r, err := core.ParseTaskRef(ref)
	if err != nil {
		t.Fatalf("parsing %q: %v", ref, err)
	}
	return r
}

func TestAPinnedCallerIsToldAnotherProjectsTaskIsNotThere(t *testing.T) {
	f := newPinFixture(t)
	_, missing := f.l.GetTask(f.pinned, pinRef(t, "secret-999"))
	if !core.IsKind(missing, core.KindNotFound) {
		t.Fatalf("a missing task = %v, want not_found", missing)
	}
	_, err := f.l.GetTask(f.pinned, pinRef(t, f.other.Ref))
	if !core.IsKind(err, core.KindNotFound) {
		t.Fatalf("a task in another project = %v, want not_found like a missing one", err)
	}
	if strings.Contains(err.Error(), f.secret.ID) {
		t.Errorf("the refusal names the other project: %v", err)
	}
	if _, err := f.l.ClaimTask(f.pinned, pinRef(t, f.other.Ref), core.ClaimInput{}); !core.IsKind(err, core.KindNotFound) {
		t.Errorf("claiming a task in another project = %v, want not_found", err)
	}
}

func TestAPinnedCallerCannotParentItsTaskUnderAnotherProjects(t *testing.T) {
	f := newPinFixture(t)
	parent := f.other.Ref
	_, err := f.l.UpdateTask(f.pinned, pinRef(t, f.mine.Ref), core.UpdateTaskInput{ParentRef: &parent})
	if !core.IsKind(err, core.KindNotFound) {
		t.Fatalf("reparenting under another project's task = %v, want not_found", err)
	}
	_, err = f.l.CreateTask(f.pinned, core.CreateTaskInput{Title: "child", ProjectRef: "fin", ParentRef: parent})
	if !core.IsKind(err, core.KindNotFound) {
		t.Fatalf("creating under another project's task = %v, want not_found", err)
	}
	got, err := f.l.GetTask(f.ctx, pinRef(t, f.mine.Ref))
	if err != nil {
		t.Fatalf("GetTask: %v", err)
	}
	if got.ParentID != "" {
		t.Errorf("parent = %q, want none", got.ParentID)
	}

	own := mustCreateTask(t, f.l, f.pinned, core.CreateTaskInput{Title: "epic", ProjectRef: "fin"})
	if _, err := f.l.UpdateTask(f.pinned, pinRef(t, f.mine.Ref), core.UpdateTaskInput{ParentRef: &own.Ref}); err != nil {
		t.Errorf("reparenting inside the pinned project: %v", err)
	}
}

func TestAPinnedCallersStatsCoverItsProjectAlone(t *testing.T) {
	f := newPinFixture(t)
	got, err := f.l.Stats(f.pinned, core.StatsInput{})
	if err != nil {
		t.Fatalf("Stats: %v", err)
	}
	if got.ProjectKey != "fin" {
		t.Errorf("stats project = %q, want fin", got.ProjectKey)
	}
	for _, o := range got.Oldest {
		if o.Title == pinSecretTitle {
			t.Errorf("stats list another project's task: %+v", o)
		}
	}
	if _, err := f.l.Stats(f.pinned, core.StatsInput{ProjectRef: "secret"}); !core.IsKind(err, core.KindNotFound) {
		t.Errorf("stats for another project = %v, want not_found", err)
	}
}

func TestAPinnedCallerListsOnlyItsProjectsTags(t *testing.T) {
	f := newPinFixture(t)
	names := func(ctx context.Context) map[string]bool {
		t.Helper()
		tags, err := f.l.ListTags(ctx)
		if err != nil {
			t.Fatalf("ListTags: %v", err)
		}
		out := map[string]bool{}
		for _, tag := range tags {
			out[tag.Name] = true
		}
		return out
	}
	if got := names(f.pinned); !got["shared"] || got["secret-only"] {
		t.Errorf("pinned tags = %v, want shared and not secret-only", got)
	}
	if got := names(f.ctx); !got["shared"] || !got["secret-only"] {
		t.Errorf("unpinned tags = %v, want both", got)
	}
}

func TestAPinnedSweepAndWakeLeaveOtherProjectsAlone(t *testing.T) {
	f := newPinFixture(t)
	for _, task := range []*core.Task{f.mine, f.other} {
		if _, err := f.l.ClaimTask(f.ctx, core.TaskRef{ID: task.ID}, core.ClaimInput{}); err != nil {
			t.Fatalf("claiming %s: %v", task.Ref, err)
		}
	}
	f.clk.Advance(24 * time.Hour)
	swept, err := f.l.SweepLeases(f.pinned, 100)
	if err != nil {
		t.Fatalf("SweepLeases: %v", err)
	}
	if swept != 1 {
		t.Errorf("pinned sweep cleared %d leases, want only its own project's", swept)
	}
	other, err := f.l.GetTask(f.ctx, core.TaskRef{ID: f.other.ID})
	if err != nil {
		t.Fatalf("GetTask: %v", err)
	}
	if other.ClaimedByActorID == "" {
		t.Error("a pinned sweep cleared another project's lease")
	}

	for _, task := range []*core.Task{f.mine, f.other} {
		until := f.clk.Now().Add(time.Hour)
		if _, err := f.l.SnoozeTask(f.ctx, core.TaskRef{ID: task.ID}, core.SnoozeInput{Until: until}); err != nil {
			t.Fatalf("snoozing %s: %v", task.Ref, err)
		}
	}
	f.clk.Advance(2 * time.Hour)
	woken, err := f.l.WakeSnoozed(f.pinned, 100)
	if err != nil {
		t.Fatalf("WakeSnoozed: %v", err)
	}
	if woken != 1 {
		t.Errorf("pinned wake cleared %d snoozes, want only its own project's", woken)
	}
}

func TestAPinnedCallerExportsOnlyItsOwnProject(t *testing.T) {
	f := newPinFixture(t)
	kinds := []core.ComponentKind{core.ComponentFieldDef, core.ComponentTag, core.ComponentProject}
	var buf bytes.Buffer
	err := f.l.ExportBundle(f.pinned, core.BundleExportInput{Kinds: kinds, ProjectRefs: []string{"secret"}}, &buf)
	if !core.IsKind(err, core.KindNotFound) {
		t.Fatalf("exporting another project = %v, want not_found", err)
	}
	buf.Reset()
	if err := f.l.ExportBundle(f.pinned, core.BundleExportInput{Kinds: kinds}, &buf); err != nil {
		t.Fatalf("ExportBundle: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, `"key":"fin"`) {
		t.Errorf("the export left out the pinned project:\n%s", out)
	}
	for _, leak := range []string{`"key":"secret"`, "secret-only"} {
		if strings.Contains(out, leak) {
			t.Errorf("the export carries %s:\n%s", leak, out)
		}
	}
}

func TestAPinnedCallerImportsOntoItsOwnProjectAlone(t *testing.T) {
	f := newPinFixture(t)
	doc := func(component string) *strings.Reader {
		return strings.NewReader(`{"record":"header","header":{"name":"b","version":1}}` + "\n" +
			`{"record":"component","component":` + component + `}` + "\n")
	}
	cases := []struct {
		name      string
		component string
		in        core.BundleImportInput
		want      core.Kind
	}{
		{"replace another project", `{"kind":"project_template","project":{"key":"secret","name":"PWNED"}}`,
			core.BundleImportInput{OnCollision: core.CollisionReplace}, core.KindForbidden},
		{"create a project", `{"kind":"project_template","project":{"key":"escape","name":"Escape"}}`,
			core.BundleImportInput{OnCollision: core.CollisionReplace}, core.KindForbidden},
		{"rename its own into a new one", `{"kind":"project_template","project":{"key":"fin","name":"Copy"}}`,
			core.BundleImportInput{OnCollision: core.CollisionRename}, core.KindForbidden},
		{"field onto another project", `{"kind":"field_def","field":{"key":"risk","type":"text","label":"PWNED"}}`,
			core.BundleImportInput{OnCollision: core.CollisionReplace, ProjectRef: "secret"}, core.KindNotFound},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, preview := range []bool{true, false} {
				in := tc.in
				in.Preview = preview
				if _, err := f.l.ImportBundle(f.pinned, doc(tc.component), in); !core.IsKind(err, tc.want) {
					t.Errorf("preview=%v: %v, want %s", preview, err, tc.want)
				}
			}
		})
	}
	secret, err := f.l.GetProject(f.ctx, "secret")
	if err != nil {
		t.Fatalf("GetProject: %v", err)
	}
	if secret.Name != "SECRET" {
		t.Errorf("another project was renamed to %q", secret.Name)
	}
	if _, err := f.l.GetProject(f.ctx, "escape"); !core.IsKind(err, core.KindNotFound) {
		t.Errorf("a pinned import created a project: %v", err)
	}

	res, err := f.l.ImportBundle(f.pinned, doc(`{"kind":"project_template","project":{"key":"fin","name":"Fin again"}}`),
		core.BundleImportInput{OnCollision: core.CollisionReplace})
	if err != nil {
		t.Fatalf("a template onto the pinned project: %v", err)
	}
	if res.Outcomes[0].Action != core.ActionUpdated {
		t.Errorf("outcome = %+v, want an update", res.Outcomes[0])
	}
}

func TestBundleWebhooksAreHeldToTheRegistrationRules(t *testing.T) {
	f := newPinFixture(t)
	for _, url := range []string{"gopher://hooks.example.com/x", "http://127.0.0.1:9/hook", "http://hooks.example.com/hook"} {
		raw := `{"record":"header","header":{"name":"b","version":1}}` + "\n" +
			`{"record":"component","component":{"kind":"webhook","webhook":{"url":"` + url + `"}}}` + "\n"
		_, err := f.l.ImportBundle(f.ctx, strings.NewReader(raw), core.BundleImportInput{OnCollision: core.CollisionReplace})
		if !core.IsKind(err, core.KindInvalid) {
			t.Errorf("importing %s = %v, want invalid", url, err)
		}
	}
	hooks, err := f.l.ListWebhooks(f.ctx)
	if err != nil {
		t.Fatalf("ListWebhooks: %v", err)
	}
	if len(hooks) != 0 {
		t.Errorf("an import stored %d endpoints it should have refused: %+v", len(hooks), hooks)
	}
}

func TestOnlyTheAuthorRewritesAComment(t *testing.T) {
	f := newPinFixture(t)
	member := seedTaskActor(t, f.l, f.scope, "bob", core.RoleMember)
	bob := taskContext(member)
	ref := core.TaskRef{ID: f.mine.ID}
	admins, err := f.l.AddComment(f.ctx, ref, "Approved for release")
	if err != nil {
		t.Fatalf("AddComment: %v", err)
	}
	if _, err := f.l.EditComment(bob, admins.ID, "NOT approved"); !core.IsKind(err, core.KindForbidden) {
		t.Errorf("a member editing someone else's comment = %v, want forbidden", err)
	}
	if err := f.l.DeleteComment(bob, admins.ID); !core.IsKind(err, core.KindForbidden) {
		t.Errorf("a member deleting someone else's comment = %v, want forbidden", err)
	}
	thread, err := f.l.ListComments(f.ctx, ref)
	if err != nil {
		t.Fatalf("ListComments: %v", err)
	}
	if len(thread) != 1 || thread[0].Body != "Approved for release" {
		t.Errorf("thread = %+v, want the comment untouched", thread)
	}

	bobs, err := f.l.AddComment(bob, ref, "mine")
	if err != nil {
		t.Fatalf("AddComment: %v", err)
	}
	if _, err := f.l.EditComment(bob, bobs.ID, "mine, revised"); err != nil {
		t.Errorf("the author editing: %v", err)
	}
	if _, err := f.l.EditComment(f.ctx, bobs.ID, "rewritten by an admin"); !core.IsKind(err, core.KindForbidden) {
		t.Errorf("an admin editing someone else's comment = %v, want forbidden", err)
	}
	if err := f.l.DeleteComment(f.pinned, bobs.ID); !core.IsKind(err, core.KindForbidden) {
		t.Errorf("a pinned token deleting someone else's comment = %v, want forbidden", err)
	}
	if err := f.l.DeleteComment(f.ctx, bobs.ID); err != nil {
		t.Errorf("an admin deleting someone else's comment: %v", err)
	}
}
