// SPDX-License-Identifier: AGPL-3.0-or-later

package web_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

// levelsOn turns task access levels on for the fixture's tenant.
func levelsOn(t *testing.T, f *fixture) {
	t.Helper()
	if _, err := f.svc.SetTenantFeature(f.ctx(), "", core.FeatureTaskAccessLevels, core.SetTenantFeatureInput{Enabled: true}); err != nil {
		t.Fatal(err)
	}
}

// levelProp is the Access level row of a task's screen and nothing else.
func levelProp(page string) string {
	from := strings.Index(page, `data-prop="level"`)
	if from < 0 {
		return ""
	}
	prop, _, _ := strings.Cut(page[from:], "</div>")
	return prop
}

func TestTheLevelPickerShowsOnlyWhileLevelsAreOn(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	task, err := f.svc.CreateTask(f.ctx(), core.CreateTaskInput{ProjectRef: "infra", Title: "board minutes"})
	if err != nil {
		t.Fatal(err)
	}
	b := f.as("alice")
	if prop := levelProp(b.page("/tasks/" + task.Ref)); prop != "" {
		t.Fatalf("with levels off the task screen draws a level:\n%s", prop)
	}
	levelsOn(t, f)
	prop := levelProp(b.page("/tasks/" + task.Ref))
	if !strings.Contains(prop, `action="/tasks/`+task.Ref+`/level"`) || !strings.Contains(prop, `value="restricted"`) {
		t.Fatalf("an admin's task screen has no level picker:\n%s", prop)
	}
	resp := b.postFrom("/tasks/"+task.Ref, "/tasks/"+task.Ref+"/level",
		url.Values{"level": {"confidential"}, "next": {"/tasks/" + task.Ref}})
	_ = resp.Body.Close()
	wantStatus(t, resp, http.StatusSeeOther)
	got, err := f.svc.GetTask(f.ctx(), core.TaskRef{ID: task.ID})
	if err != nil || got.Level != core.LevelConfidential {
		t.Fatalf("after the picker the task is %v, %q", err, got.Level)
	}
	list := b.page("/tasks?q=project:infra")
	row := between(t, list, task.Ref, "</li>")
	if !strings.Contains(row, `class="levelbadge lv-confidential"`) {
		t.Errorf("the listing row carries no level badge:\n%s", row)
	}
}

func TestTheAdminScreensDrawCeilingsOnlyWhileLevelsAreOn(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	b := f.as("alice")
	if page := b.page("/admin/tenant"); strings.Contains(page, `action="/admin/tenant/ceilings"`) ||
		strings.Contains(page, `action="/admin/tenant/members/ceiling"`) {
		t.Fatal("with levels off the tenant screen draws ceilings")
	}
	if page := b.page("/projects/infra/settings"); strings.Contains(page, `action="/projects/infra/level"`) ||
		strings.Contains(page, `name="ceiling"`) {
		t.Fatal("with levels off the project settings draw level controls")
	}
	levelsOn(t, f)
	if _, err := f.svc.AddMember(f.ctx(), f.actorA.ID, core.RoleAdmin); err != nil && !core.IsKind(err, core.KindConflict) {
		t.Fatal(err)
	}
	tenant := b.page("/admin/tenant")
	for _, want := range []string{`action="/admin/tenant/ceilings"`, `name="viewer_ceiling"`, `action="/admin/tenant/members/ceiling"`} {
		if !strings.Contains(tenant, want) {
			t.Errorf("the tenant screen lacks %s", want)
		}
	}
	resp := b.postFrom("/admin/tenant", "/admin/tenant/ceilings", url.Values{"viewer_ceiling": {"public"}, "member_ceiling": {"internal"}})
	_ = resp.Body.Close()
	wantStatus(t, resp, http.StatusSeeOther)
	got, err := f.svc.GetTenant(f.ctx(), "")
	if err != nil || got.RoleCeilings[core.RoleViewer] != core.LevelPublic || got.RoleCeilings[core.RoleMember] != core.LevelInternal {
		t.Errorf("after saving, role ceilings are %v (%v)", got.RoleCeilings, err)
	}
	settings := b.page("/projects/infra/settings")
	if !strings.Contains(settings, `action="/projects/infra/level"`) || !strings.Contains(settings, `id="grant-ceiling"`) {
		t.Error("with levels on the project settings lack the default level or the grant ceiling")
	}
	resp = b.postFrom("/projects/infra/settings", "/projects/infra/level", url.Values{"default_level": {"public"}})
	_ = resp.Body.Close()
	wantStatus(t, resp, http.StatusSeeOther)
	if p, err := f.svc.GetProject(f.ctx(), "infra"); err != nil || p.DefaultLevel != core.LevelPublic {
		t.Errorf("after saving, the default level is %v, %q", err, p.DefaultLevel)
	}
	if page := b.page("/admin/tokens"); !strings.Contains(page, `id="token-ceiling"`) {
		t.Error("the token form has no ceiling with levels on")
	}
}

func TestTheWebhookScreenMarksAnEndpointWithoutAnOwner(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	levelsOn(t, f)
	b := f.as("alice")
	if _, err := f.svc.PutWebhook(f.ctx(), core.WebhookInput{URL: "https://hooks.example.com/levels", Active: true}); err != nil {
		t.Fatal(err)
	}
	row := between(t, b.page("/admin/webhooks"), "https://hooks.example.com/levels", "</li>")
	if strings.Contains(row, "public tasks only") || !strings.Contains(row, `action="/admin/webhooks/owner"`) {
		t.Fatalf("an owned endpoint's row:\n%s", row)
	}
}
