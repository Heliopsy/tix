// SPDX-License-Identifier: AGPL-3.0-or-later

package web_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

// accessSection is the People and access section of a settings page, empty
// when it is not drawn.
func accessSection(page string) string {
	start := strings.Index(page, `<section class="projset" id="access"`)
	if start < 0 {
		return ""
	}
	section, _, _ := strings.Cut(page[start:], "</section>")
	return section
}

// grantOn gives a subject a role on a project through the service, as alice.
func grantOn(t *testing.T, f *fixture, key, subject string, role core.ProjectRole) {
	t.Helper()
	if _, err := f.svc.PutProjectGrant(aliceCtx(f), key, core.ProjectGrantInput{Subject: subject, Role: role}); err != nil {
		t.Fatalf("granting %s %s on %s: %v", subject, role, key, err)
	}
}

// TestProjectSettingsDrawPeopleAndAccessToWhoMayManage pins who sees the
// section: a tenant admin and a tenant viewer granted manager see it, with
// the Add access button and the restriction form, while a plain member does
// not, on a settings page that still draws.
func TestProjectSettingsDrawPeopleAndAccessToWhoMayManage(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	mia := seedActor(t, f.store, f.tenantA.ID, "mia", core.RoleViewer)
	grantOn(t, f, "infra", "mia", core.ProjectRoleManager)

	for _, who := range []string{"alice", "viewer:" + mia.ID} {
		section := accessSection(f.as(who).page("/projects/infra/settings"))
		if !strings.Contains(section, `<h2 id="projset-access">People and access</h2>`) {
			t.Fatalf("%s gets no People and access section:\n%s", who, section)
		}
		if !strings.Contains(section, `href="/projects/infra/settings?dialog=grant-new#grant-new" data-dlg-open="grant-new"`) {
			t.Errorf("%s's section has no Add access opener:\n%s", who, section)
		}
		if !strings.Contains(section, `action="/projects/infra/restriction"`) {
			t.Errorf("%s's section has no restriction form:\n%s", who, section)
		}
	}

	page := f.as("member:someone-else").page("/projects/infra/settings")
	if accessSection(page) != "" || strings.Contains(page, `<dialog id="grant-new"`) {
		t.Error("a member who may not manage the project is drawn People and access")
	}
}

// TestProjectAccessGrantsRestrictsAndRemovesWithoutScripting walks the
// section's three forms as plain posts: a grant is listed with its role, the
// restriction keeps a viewer without a grant out, and a removal confirmed in
// its dialog takes the grant away.
func TestProjectAccessGrantsRestrictsAndRemovesWithoutScripting(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	vera := seedActor(t, f.store, f.tenantA.ID, "vera", core.RoleViewer)
	b := f.as("alice")

	resp := b.post("/projects/infra/grants", url.Values{"subject": {"vera"}, "role": {"viewer"}})
	_ = resp.Body.Close()
	wantStatus(t, resp, http.StatusSeeOther)
	if loc := resp.Header.Get("Location"); !strings.HasPrefix(loc, "/projects/infra/settings?flash=") || !strings.HasSuffix(loc, "#access") {
		t.Errorf("a grant does not return to the section: %q", loc)
	}
	page := b.page("/projects/infra/settings")
	if !strings.Contains(accessSection(page), "<td>vera</td><td>viewer</td>") {
		t.Fatalf("the grant is not listed:\n%s", accessSection(page))
	}

	resp = b.post("/projects/infra/restriction", url.Values{"restricted": {"1"}})
	_ = resp.Body.Close()
	wantStatus(t, resp, http.StatusSeeOther)
	restrict := formAt(t, b.page("/projects/infra/settings"), "/projects/infra/restriction")
	if !strings.Contains(restrict, `name="restricted" value="1" checked`) {
		t.Errorf("the section does not show the project as restricted:\n%s", restrict)
	}
	if strings.Contains(f.as("viewer:someone-else").page("/projects"), `href="/projects/infra"`) {
		t.Error("a viewer without a grant still finds the restricted project listed")
	}
	f.as("viewer:" + vera.ID).page("/projects/infra")

	remove := dialogBlock(b.page("/projects/infra/settings"), "ungrant-0")
	if !strings.Contains(remove, `action="/projects/infra/grants/remove"`) || !strings.Contains(remove, `<button class="danger" type="submit">Remove access</button>`) {
		t.Fatalf("removing a grant is not confirmed in a dialog:\n%s", remove)
	}
	if strings.Count(b.page("/projects/infra/settings"), `action="/projects/infra/grants/remove"`) != 1 {
		t.Error("the remove form is drawn outside its dialog too")
	}
	resp = b.post("/projects/infra/grants/remove", url.Values{"subject": {"vera"}})
	_ = resp.Body.Close()
	wantStatus(t, resp, http.StatusSeeOther)
	if strings.Contains(accessSection(b.page("/projects/infra/settings")), "<td>vera</td>") {
		t.Error("the removed grant is still listed")
	}
	got := f.as("viewer:" + vera.ID).get("/projects/infra/settings")
	defer func() { _ = got.Body.Close() }()
	wantStatus(t, got, http.StatusNotFound)
}

// TestARestrictedProjectsSettingsAreNotFoundWithoutAccess pins that the
// settings screen of a project hidden from the reader answers as if there
// were no such project.
func TestARestrictedProjectsSettingsAreNotFoundWithoutAccess(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	if _, err := f.svc.SetProjectRestricted(aliceCtx(f), "infra", core.ProjectRestrictionInput{Restricted: true}); err != nil {
		t.Fatal(err)
	}
	resp := f.as("member:someone-else").get("/projects/infra/settings")
	defer func() { _ = resp.Body.Close() }()
	wantStatus(t, resp, http.StatusNotFound)
}

// TestARefusedGrantComesBackInItsDialog pins that a grant to a handle that
// names nobody draws the settings again with Add access open, holding what
// was typed and the refusal beside the field.
func TestARefusedGrantComesBackInItsDialog(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	resp := f.as("alice").post("/projects/infra/grants", url.Values{"subject": {"nobody-here"}, "role": {"maintainer"}})
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode == http.StatusSeeOther || resp.StatusCode == http.StatusOK {
		t.Fatalf("a grant to nobody answers %d", resp.StatusCode)
	}
	dlg := dialogBlock(readAll(t, resp), "grant-new")
	if !strings.Contains(dlg, `data-dlg open>`) {
		t.Fatalf("the refused grant does not come back with its dialog open:\n%s", dlg)
	}
	if !strings.Contains(dlg, `name="subject" value="nobody-here"`) || !strings.Contains(dlg, `<option value="maintainer" selected>`) {
		t.Errorf("the dialog does not hold what was typed:\n%s", dlg)
	}
	if !strings.Contains(dlg, `aria-invalid="true"`) {
		t.Errorf("the refusal is not beside the subject:\n%s", dlg)
	}
}

// TestAViewerGrantedMemberIsOfferedNewTask pins that the board's create
// affordance follows the reader's role in the project: a tenant viewer
// granted member is offered New task in a column's menu, one without the
// grant is not.
func TestAViewerGrantedMemberIsOfferedNewTask(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	vera := seedActor(t, f.store, f.tenantA.ID, "vera", core.RoleViewer)
	before := f.as("viewer:" + vera.ID).page("/projects/infra?view=board")
	if strings.Contains(before, `class="groupmenu-add"`) {
		t.Fatal("a tenant viewer without a grant is offered New task")
	}
	grantOn(t, f, "infra", "vera", core.ProjectRoleMember)
	after := f.as("viewer:" + vera.ID).page("/projects/infra?view=board")
	if !strings.Contains(after, `<form method="post" action="/tasks" class="groupmenu-add">`) {
		t.Error("a tenant viewer granted member is not offered New task")
	}
}
