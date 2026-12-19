// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

// auditKeys lists each entry as "action subject_type", in listing order.
func auditKeys(t *testing.T, l *Local, ctx context.Context, f core.AuditFilter) []string {
	t.Helper()
	if f.Page.Limit == 0 {
		f.Page.Limit = 200
	}
	entries, _, err := l.ListAudit(ctx, f)
	if err != nil {
		t.Fatalf("ListAudit(%+v): %v", f, err)
	}
	out := make([]string, 0, len(entries))
	for _, e := range entries {
		out = append(out, e.Action+" "+e.SubjectType)
	}
	return out
}

func TestEverythingAboutATaskIncludesItsComments(t *testing.T) {
	f := newAccessFixture(t)
	ref := core.TaskRef{ID: f.infraT.ID}
	comment, err := f.l.AddComment(f.admin, ref, "the certificate is rotated")
	if err != nil {
		t.Fatalf("AddComment: %v", err)
	}
	if _, err := f.l.AddComment(f.admin, core.TaskRef{ID: f.secretT.ID}, "elsewhere"); err != nil {
		t.Fatalf("AddComment: %v", err)
	}
	entries, _, err := f.l.ListAudit(f.admin, core.AuditFilter{TaskIDs: []string{f.infraT.Ref}, Page: core.Page{Limit: 50}})
	if err != nil {
		t.Fatalf("ListAudit by task: %v", err)
	}
	var sawComment, sawTask bool
	for _, e := range entries {
		if e.TaskID != f.infraT.ID {
			t.Errorf("task:%s kept %s %s about task %q", f.infraT.Ref, e.Action, e.SubjectType, e.TaskID)
		}
		sawComment = sawComment || e.SubjectID == comment.ID
		sawTask = sawTask || (e.SubjectType == "task" && e.Action == "task.create")
	}
	if !sawComment || !sawTask {
		t.Errorf("task:%s found the comment %v and the creation %v, want both", f.infraT.Ref, sawComment, sawTask)
	}
	byWord := auditKeys(t, f.l, f.admin, core.AuditFilter{Text: strings.ToUpper(f.infraT.Ref)})
	if !slices.Contains(byWord, "comment.add comment") {
		t.Errorf("searching for %s missed its comment: %v", f.infraT.Ref, byWord)
	}
}

func TestAuditFilterExpressionIsAnsweredWhole(t *testing.T) {
	f := newAccessFixture(t)
	if _, err := f.l.AddComment(f.admin, core.TaskRef{ID: f.infraT.ID}, "hello"); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		expr string
		keep func(string) bool
	}{
		{"action:task.*", func(k string) bool { return strings.HasPrefix(k, "task.") }},
		{"-action:task.*", func(k string) bool { return !strings.HasPrefix(k, "task.") }},
		{"kind:task kind:comment", func(k string) bool {
			return strings.HasSuffix(k, " task") || strings.HasSuffix(k, " comment")
		}},
		{"-kind:comment", func(k string) bool { return !strings.HasSuffix(k, " comment") }},
		{"project:infra kind:task", func(k string) bool { return strings.HasSuffix(k, " task") }},
	} {
		got := auditKeys(t, f.l, f.admin, core.AuditFilter{Expr: tc.expr})
		if len(got) == 0 {
			t.Errorf("%q kept nothing", tc.expr)
		}
		for _, k := range got {
			if !tc.keep(k) {
				t.Errorf("%q kept %q", tc.expr, k)
			}
		}
	}
	inSecret := auditKeys(t, f.l, f.admin, core.AuditFilter{Expr: "project:SECRET kind:task"})
	inInfra := auditKeys(t, f.l, f.admin, core.AuditFilter{Expr: "project:infra kind:task"})
	if len(inSecret) != 1 || len(inInfra) != 1 {
		t.Errorf("project:secret kept %v and project:infra %v, want one task creation each", inSecret, inInfra)
	}
	all := auditKeys(t, f.l, f.admin, core.AuditFilter{})
	secret := auditKeys(t, f.l, f.admin, core.AuditFilter{Expr: "project:secret"})
	notSecret := auditKeys(t, f.l, f.admin, core.AuditFilter{Expr: "-project:secret"})
	if len(secret) == 0 || len(notSecret)+len(secret) != len(all) {
		t.Errorf("project:secret kept %d and -project:secret %d of %d entries", len(secret), len(notSecret), len(all))
	}
}

func TestAuditFilterRefusesWhatNamesNothing(t *testing.T) {
	f := newAccessFixture(t)
	for _, tc := range []struct {
		filter core.AuditFilter
		kind   core.Kind
		want   string
	}{
		{core.AuditFilter{Expr: "status:todo"}, core.KindInvalid, "unknown activity filter key"},
		{core.AuditFilter{Expr: "kind:spaceship"}, core.KindInvalid, "unknown kind"},
		{core.AuditFilter{SubjectTypes: []string{"spaceship"}}, core.KindInvalid, "unknown kind"},
		{core.AuditFilter{Expr: "project:nosuch"}, core.KindNotFound, "no project"},
		{core.AuditFilter{Expr: "task:infra-999"}, core.KindNotFound, "no task"},
		{core.AuditFilter{Expr: "actor:nobody"}, core.KindNotFound, "no actor"},
		{core.AuditFilter{Expr: "since:2026-02-01 until:2026-01-01"}, core.KindInvalid, "ends before it starts"},
		{core.AuditFilter{Sources: []core.Source{"pigeon"}}, core.KindInvalid, "unknown source"},
	} {
		_, _, err := f.l.ListAudit(f.admin, tc.filter)
		if !core.IsKind(err, tc.kind) || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("ListAudit(%+v) = %v, want %s mentioning %q", tc.filter, err, tc.kind, tc.want)
		}
	}
}

func TestAuditFilterKeepsHiddenProjectsHidden(t *testing.T) {
	f := newAccessFixture(t)
	f.restrict(t, "secret", true)
	if _, _, err := f.l.ListAudit(f.mo, core.AuditFilter{Expr: "project:secret"}); !core.IsKind(err, core.KindNotFound) {
		t.Errorf("project:secret for a reader it is hidden from = %v, want not found", err)
	}
	if _, _, err := f.l.ListAudit(f.mo, core.AuditFilter{Expr: "task:" + f.secretT.Ref}); !core.IsKind(err, core.KindNotFound) {
		t.Errorf("task:%s for a reader it is hidden from = %v, want not found", f.secretT.Ref, err)
	}
	for _, k := range auditKeys(t, f.l, f.mo, core.AuditFilter{Expr: "-project:infra"}) {
		if k == "task.create task" {
			t.Errorf("-project:infra showed a task creation the reader cannot see")
		}
	}
	facets, err := f.l.AuditFacets(f.mo)
	if err != nil {
		t.Fatalf("AuditFacets: %v", err)
	}
	if len(facets.Kinds) != len(core.AuditKinds()) || len(facets.Vias) != len(core.ViaKinds) {
		t.Errorf("facets offer %d kinds and %d channels", len(facets.Kinds), len(facets.Vias))
	}
}

func TestAuditTextFindsAnActorByName(t *testing.T) {
	f := newAccessFixture(t)
	if _, err := f.l.CreateTask(taskContext(f.moA), core.CreateTaskInput{Title: "by mo", ProjectRef: "infra"}); err != nil {
		t.Fatalf("CreateTask as mo: %v", err)
	}
	entries, _, err := f.l.ListAudit(f.admin, core.AuditFilter{Expr: `"mo" kind:task`, Page: core.Page{Limit: 50}})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e := range entries {
		found = found || e.ActorID == f.moA.ID
	}
	if !found {
		t.Error("searching for an actor's handle did not find what they did")
	}
	mine := auditKeys(t, f.l, taskContext(f.moA), core.AuditFilter{Expr: "actor:me"})
	if len(mine) != 1 {
		t.Errorf("actor:me as mo = %v, want mo's one creation", mine)
	}
	for _, f2 := range []core.AuditFilter{{Expr: "actor:@mo"}, {Expr: "actor:MO"}, {ActorIDs: []string{"@mo"}}} {
		if got := auditKeys(t, f.l, f.admin, f2); len(got) != len(mine) {
			t.Errorf("%+v found %v, want what actor:me found as mo, %v", f2, got, mine)
		}
	}
}

func TestAuditDisplayNamesTheRow(t *testing.T) {
	f := newAccessFixture(t)
	if _, err := f.l.AddComment(f.admin, core.TaskRef{ID: f.infraT.ID}, "hello"); err != nil {
		t.Fatal(err)
	}
	entries, _, err := f.l.ListAudit(f.admin, core.AuditFilter{Expr: "task:" + f.infraT.Ref, Display: true,
		Page: core.Page{Limit: 50}})
	if err != nil {
		t.Fatal(err)
	}
	var comment *core.AuditDisplay
	for _, e := range entries {
		if e.Display == nil {
			t.Fatalf("entry %s has no display", e.Action)
		}
		if e.SubjectType == "comment" {
			comment = e.Display
		}
	}
	if comment == nil {
		t.Fatal("no comment entry")
	}
	ref := strings.ToUpper(f.infraT.Ref)
	if comment.SubjectLabel != "a comment on "+ref || comment.SubjectRef != ref ||
		!strings.HasPrefix(comment.SubjectLink, "/tasks/"+f.infraT.Ref+"#comment-") {
		t.Errorf("comment display = %+v", comment)
	}
	if comment.Project == nil || comment.Project.Key != "infra" {
		t.Errorf("comment project = %+v, want infra", comment.Project)
	}
	if comment.Actor == nil || comment.Actor.Name == "" || comment.Summary == "" || comment.KindLabel != "Comments" {
		t.Errorf("comment display = %+v", comment)
	}
	if comment.Task == nil || comment.Task.ID != f.infraT.ID || comment.Task.Ref != ref || comment.Task.Title != "open work" {
		t.Errorf("comment task = %+v, want %s open work", comment.Task, ref)
	}
	plain, _, err := f.l.ListAudit(f.admin, core.AuditFilter{Page: core.Page{Limit: 1}})
	if err != nil || len(plain) != 1 || plain[0].Display != nil {
		t.Errorf("a listing that did not ask for display carries one: %+v %v", plain, err)
	}
}

// A token that may read the log but not tasks or projects still gets rows
// that name them: the entries' snapshots already hold those names.
func TestAuditDisplayNeedsOnlyTheAuditScope(t *testing.T) {
	f := newAccessFixture(t)
	narrow := core.WithActor(context.Background(), &core.Actor{ID: f.moA.ID, TenantID: f.moA.TenantID,
		Kind: core.ActorAgent, Handle: "auditor", TokenID: "t-audit", Scopes: []core.Scope{core.ScopeAuditRead}})
	if _, _, err := f.l.ListProjects(narrow, core.ProjectFilter{}); !core.IsKind(err, core.KindForbidden) {
		t.Fatalf("the audit-only caller lists projects (%v), so this test proves nothing", err)
	}
	entries, _, err := f.l.ListAudit(narrow, core.AuditFilter{SubjectType: "task", Actions: []string{"task.create"},
		Display: true, Page: core.Page{Limit: 50}})
	if err != nil {
		t.Fatal(err)
	}
	named := 0
	for _, e := range entries {
		if e.SubjectID != f.infraT.ID {
			continue
		}
		named++
		d := e.Display
		if d == nil || d.Task == nil || d.Task.Title != "open work" || d.Project == nil || d.Project.Key != "infra" ||
			d.Actor == nil || d.Actor.Handle == "" {
			t.Errorf("an audit-only caller reads %+v", d)
		}
	}
	if named != 1 {
		t.Fatalf("found %d creations of the infra task, want 1", named)
	}
}

func TestFacetsListEveryActionWithALabel(t *testing.T) {
	f := newAccessFixture(t)
	facets, err := f.l.AuditFacets(f.admin)
	if err != nil {
		t.Fatal(err)
	}
	labels := map[string]core.AuditAction{}
	for _, a := range facets.Actions {
		labels[a.Value] = a
	}
	for _, k := range core.AuditKinds() {
		for _, a := range k.Actions {
			if got := labels[a]; got.Label == "" || !slices.Contains(got.Kinds, k.Type) {
				t.Errorf("action %s is listed as %+v", a, got)
			}
		}
	}
	if len(labels) != len(facets.Actions) {
		t.Errorf("%d actions listed, %d distinct: an action shared by kinds is listed twice", len(facets.Actions), len(labels))
	}
	for action, want := range map[string]string{"task.update": "Task update", "task.lease_expire": "Task lease expire",
		"user.totp.clear": "User TOTP clear"} {
		if labels[action].Label != want {
			t.Errorf("%s reads %q, want %q", action, labels[action].Label, want)
		}
	}
}

// A folded listing marks a run of one actor's work on a task on every entry
// of it, and reads past its limit rather than end inside the run, so the
// cursor resumes after the run and the next page holds none of it.
func TestAFoldedAuditPageFinishesTheRunItIsIn(t *testing.T) {
	f := newAccessFixture(t)
	for i := range 4 {
		if _, err := f.l.AddComment(f.admin, core.TaskRef{ID: f.infraT.ID}, "step "+string(rune('a'+i))); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := f.l.AddComment(f.admin, core.TaskRef{ID: f.secretT.ID}, "elsewhere"); err != nil {
		t.Fatal(err)
	}
	page := core.Page{Limit: 2, Sort: "seq", Direction: core.Descending}
	plain, _, err := f.l.ListAudit(f.admin, core.AuditFilter{Expr: "kind:comment", Display: true, Page: page})
	if err != nil {
		t.Fatal(err)
	}
	if len(plain) != 2 || plain[1].Display.Run != nil {
		t.Fatalf("an unfolded listing returned %d entries, the second with run %+v", len(plain), plain[1].Display.Run)
	}

	entries, next, err := f.l.ListAudit(f.admin, core.AuditFilter{Expr: "kind:comment", Fold: true, Page: page})
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 5 {
		t.Fatalf("the folded page holds %d entries, want the lone comment and the whole run of 4", len(entries))
	}
	if entries[0].Display == nil || entries[0].Display.Run != nil {
		t.Errorf("the lone comment carries %+v, want a display and no run", entries[0].Display)
	}
	admin, _ := core.ActorFrom(f.admin)
	want := core.AuditRun{Count: 4, FirstSeq: entries[4].Seq, LastSeq: entries[1].Seq,
		Summary: admin.Handle + " commented on " + strings.ToUpper(f.infraT.Ref) + " 4 times"}
	for i, e := range entries[1:] {
		if e.Display == nil || e.Display.Run == nil || *e.Display.Run != want {
			t.Errorf("run entry %d carries %+v, want %+v", i, e.Display, want)
		}
	}
	if next == "" {
		return
	}
	rest, _, err := f.l.ListAudit(f.admin, core.AuditFilter{Expr: "kind:comment", Fold: true,
		Page: core.Page{Limit: 2, Sort: "seq", Direction: core.Descending, Cursor: next}})
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range rest {
		if e.Seq >= want.FirstSeq {
			t.Errorf("the next page repeats entry %d of the run", e.Seq)
		}
	}
}
