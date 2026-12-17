// SPDX-License-Identifier: AGPL-3.0-or-later

package tui

import (
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/heliopsy/tix/internal/capability"
	"github.com/heliopsy/tix/internal/core"
)

// accessModel opens the project screen on a project whose access the fake
// holds, the way setupModel does.
func accessModel(t *testing.T, restricted bool, grants ...core.ProjectGrant) (Model, *fakeService) {
	t.Helper()
	m := boardModel(t)
	svc := setupService()
	svc.access = map[string]*core.ProjectAccess{"infra": {Project: "infra", Restricted: restricted,
		Grants: append([]core.ProjectGrant{}, grants...)}}
	m.svc = svc
	m, cmd := m.reduce(pressKey("w"))
	m, _ = m.reduce(run(t, cmd))
	if m.view != viewProject {
		t.Fatalf("w did not open the project screen; view = %v", m.view)
	}
	return m, svc
}

// afterAction feeds an action's result back and reads the project again, as
// the batch the action answers with would.
func afterAction(t *testing.T, m Model, cmd tea.Cmd) Model {
	t.Helper()
	m, _ = m.reduce(run(t, cmd))
	if m.err != "" {
		t.Fatalf("the action failed: %s", m.err)
	}
	m, _ = m.reduce(run(t, m.loadProject(m.setupRef())))
	return m
}

// grantRow is the one row of the access section naming a subject.
func grantRow(t *testing.T, frame, subject string) (string, bool) {
	t.Helper()
	for _, l := range strings.Split(setupSection(t, frame, "access:"), "\n") {
		if strings.HasPrefix(strings.TrimSpace(l), subject+" ") {
			return l, true
		}
	}
	return "", false
}

func TestTheProjectScreenStatesItsAccess(t *testing.T) {
	for _, tc := range []struct {
		name       string
		restricted bool
		grants     []core.ProjectGrant
		want       []string
		absent     []string
	}{
		{name: "open, no grants", want: []string{"no, the whole tenant sees it", "none; tenant roles apply"}},
		{name: "restricted with grants", restricted: true,
			grants: []core.ProjectGrant{{Subject: "bob", Role: core.ProjectRoleViewer},
				{Subject: "group:ops", Role: core.ProjectRoleManager}},
			want:   []string{"yes, only tenant admins", "grants (2)"},
			absent: []string{"none; tenant roles apply"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, svc := accessModel(t, tc.restricted, tc.grants...)
			frame := m.Frame()
			section := setupSection(t, frame, "access:")
			for _, w := range tc.want {
				if !strings.Contains(section, w) {
					t.Errorf("the access section does not say %q:\n%s", w, section)
				}
			}
			for _, a := range tc.absent {
				if strings.Contains(section, a) {
					t.Errorf("the access section says %q:\n%s", a, section)
				}
			}
			for _, g := range tc.grants {
				row, ok := grantRow(t, frame, g.Subject)
				if !ok || !strings.HasSuffix(strings.TrimSpace(row), string(g.Role)) {
					t.Errorf("the grant of %s is drawn as %q, want role %s", g.Subject, row, g.Role)
				}
			}
			if !slices.Contains(svc.accessAsked, "infra") {
				t.Errorf("the screen did not read the project's access: %v", svc.accessAsked)
			}
		})
	}
}

func TestGrantingFromTheProjectScreen(t *testing.T) {
	for _, tc := range []struct {
		name     string
		existing []core.ProjectGrant
		subject  string
		role     core.ProjectRole
	}{
		{name: "a new handle", subject: "bob", role: core.ProjectRoleViewer},
		{name: "a group", subject: "group:ops", role: core.ProjectRoleMaintainer},
		{name: "replacing a role", existing: []core.ProjectGrant{{Subject: "bob", Role: core.ProjectRoleViewer}},
			subject: "bob", role: core.ProjectRoleManager},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, svc := accessModel(t, false, tc.existing...)
			m, _ = m.reduce(pressKey("A"))
			if !m.form.Open() || m.form.Kind != formGrant {
				t.Fatalf("A did not open the grant form: %+v", m.form)
			}
			m, cmd := fill(t, m, map[string]string{"subject": tc.subject, "role": string(tc.role)})
			m = afterAction(t, m, cmd)

			want := core.ProjectGrantInput{Subject: tc.subject, Role: tc.role}
			if !slices.Contains(svc.grantsPut, want) {
				t.Fatalf("the grant sent was %+v, want %+v", svc.grantsPut, want)
			}
			row, ok := grantRow(t, m.Frame(), tc.subject)
			if !ok || !strings.HasSuffix(strings.TrimSpace(row), string(tc.role)) {
				t.Errorf("after granting, %s is drawn as %q", tc.subject, row)
			}
		})
	}
}

func TestAGrantWithNoSubjectIsNotSent(t *testing.T) {
	m, svc := accessModel(t, false)
	m, _ = m.reduce(pressKey("A"))
	m, cmd := fill(t, m, map[string]string{"subject": "  "})
	if cmd != nil {
		if _, ok := cmd().(actionMsg); ok {
			t.Fatal("a grant with no subject was sent")
		}
	}
	if !m.form.Open() || !strings.Contains(m.err, "subject") {
		t.Errorf("the form closed without saying a subject is needed: err=%q", m.err)
	}
	if len(svc.grantsPut) != 0 {
		t.Errorf("the service was asked: %v", svc.grantsPut)
	}
}

func TestRemovingAGrantNamesItAndTakesItAway(t *testing.T) {
	grants := []core.ProjectGrant{{Subject: "bob", Role: core.ProjectRoleViewer},
		{Subject: "group:ops", Role: core.ProjectRoleMember}}
	for _, tc := range []struct {
		name  string
		pick  string
		agree bool
	}{
		{name: "agreed", pick: "group:ops", agree: true},
		{name: "cancelled", pick: "bob"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, svc := accessModel(t, false, grants...)
			m, _ = m.reduce(pressKey("U"))
			if !m.form.Open() || m.form.Kind != formUngrant {
				t.Fatalf("U did not open the grant picker: %+v", m.form)
			}
			m, _ = fill(t, m, map[string]string{"subject": tc.pick})
			if !m.confirm.Open() || m.confirm.Kind != confirmRemoveGrant {
				t.Fatalf("picking a grant asked nothing: %+v", m.confirm)
			}
			if q := m.confirm.Question(); !strings.Contains(q, tc.pick) || !strings.Contains(q, "INFRA") {
				t.Errorf("the confirmation does not name the grant and the project: %q", q)
			}
			if !tc.agree {
				m, cmd := m.reduce(pressKey("esc"))
				if cmd != nil || m.confirm.Open() || len(svc.grantsGone) != 0 {
					t.Fatalf("cancelling still removed a grant: %v", svc.grantsGone)
				}
				return
			}
			m, cmd := m.reduce(pressKey("y"))
			m = afterAction(t, m, cmd)
			if !slices.Equal(svc.grantsGone, []string{tc.pick}) {
				t.Fatalf("removed %v, want only %s", svc.grantsGone, tc.pick)
			}
			if _, ok := grantRow(t, m.Frame(), tc.pick); ok {
				t.Errorf("the removed grant of %s is still drawn", tc.pick)
			}
		})
	}
}

func TestRemovingAGrantFromAProjectWithNoneSaysSo(t *testing.T) {
	m, _ := accessModel(t, false)
	m, cmd := m.reduce(pressKey("U"))
	if cmd != nil || m.form.Open() || m.confirm.Open() {
		t.Fatal("U opened something on a project with no grants")
	}
	if !strings.Contains(m.err, "no grants") {
		t.Errorf("the refusal says %q", m.err)
	}
	footer := lastLine(m.Frame())
	if strings.Contains(footer, descUngrant) {
		t.Errorf("the footer offers a removal with nothing to remove: %q", footer)
	}
}

func TestTogglingTheRestriction(t *testing.T) {
	for _, tc := range []struct {
		name       string
		restricted bool
		kind       confirmKind
		want       string
	}{
		{name: "restrict an open project", kind: confirmRestrict, want: "yes, only tenant admins"},
		{name: "open a restricted one", restricted: true, kind: confirmUnrestrict, want: "no, the whole tenant"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, svc := accessModel(t, tc.restricted)
			m, _ = m.reduce(pressKey("Z"))
			if !m.confirm.Open() || m.confirm.Kind != tc.kind {
				t.Fatalf("Z asked %+v, want kind %v", m.confirm, tc.kind)
			}
			if len(svc.restrictions) != 0 {
				t.Fatal("the restriction changed before the reader agreed")
			}
			m, cmd := m.reduce(pressKey("y"))
			m = afterAction(t, m, cmd)
			if !slices.Equal(svc.restrictions, []bool{!tc.restricted}) {
				t.Fatalf("sent %v, want [%v]", svc.restrictions, !tc.restricted)
			}
			if row := setupRow(t, m.Frame(), "access:", "restricted"); !strings.Contains(row, tc.want) {
				t.Errorf("after the toggle the restriction row says %q", row)
			}
		})
	}
}

func TestARefusedAccessReadIsSaidAndOffersNothing(t *testing.T) {
	m := boardModel(t)
	svc := setupService()
	svc.accessErr = core.Forbidden("project.grant on infra")
	m.svc = svc
	m, cmd := m.reduce(pressKey("w"))
	m, _ = m.reduce(run(t, cmd))
	if m.view != viewProject {
		t.Fatalf("a refused access read kept the project screen shut: %v", m.view)
	}
	frame := m.Frame()
	if section := setupSection(t, frame, "access:"); !strings.Contains(section, accessRefused) {
		t.Errorf("the access section does not say it was refused:\n%s", section)
	}
	footer := lastLine(frame)
	for _, d := range []string{descGrant, descUngrant, descRestrict} {
		if strings.Contains(footer, d) {
			t.Errorf("the footer offers %q although the access read was refused: %q", d, footer)
		}
	}
	for _, press := range []string{"A", "U", "Z"} {
		next, cmd := m.reduce(pressKey(press))
		if cmd != nil || next.form.Open() || next.confirm.Open() {
			t.Errorf("%q opened something although the access read was refused", press)
		}
		if next.err != accessRefused {
			t.Errorf("%q said %q, want %q", press, next.err, accessRefused)
		}
	}
	if len(svc.grantsPut)+len(svc.grantsGone)+len(svc.restrictions) != 0 {
		t.Error("a refused reader still reached the service")
	}
}

func TestAReaderWhoMayNotManageAccessNeitherReadsNorIsOfferedIt(t *testing.T) {
	actor := &core.Actor{ID: "r", TenantID: "t", Kind: core.ActorAgent,
		Scopes: []core.Scope{core.ScopeProjectRead, core.ScopeWorkflowRead, core.ScopeTaskRead}}
	m := New(Config{Access: capability.TUIAccess(actor), Actor: actor, Environ: []string{"NO_COLOR=1"}})
	m.width, m.height = 120, 40
	svc := setupService()
	m.svc = svc
	m, _ = m.reduce(projectsMsg{projects: svc.projects})
	m, cmd := m.reduce(pressKey("w"))
	m, _ = m.reduce(run(t, cmd))
	if m.view != viewProject {
		t.Fatalf("the reader cannot open the project screen: %v", m.view)
	}
	if len(svc.accessAsked) != 0 {
		t.Errorf("the screen read access for a reader who may not manage it: %v", svc.accessAsked)
	}
	if strings.Contains(m.Frame(), "access:") {
		t.Error("the screen draws an access section for a reader never offered it")
	}
	for _, press := range []string{"A", "U", "Z"} {
		next, cmd := m.reduce(pressKey(press))
		if cmd != nil || next.form.Open() || next.confirm.Open() {
			t.Errorf("%q opened something for a reader who may not press it", press)
		}
	}
}

func TestTheProjectsViewMarksARestrictedProject(t *testing.T) {
	for _, tc := range []struct {
		name       string
		restricted bool
		want       bool
	}{
		{name: "restricted", restricted: true, want: true},
		{name: "open", want: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, svc := starProjectsModel(t)
			svc.projects[0].Restricted = tc.restricted
			m, _ = m.reduce(projectsMsg{projects: svc.projects})
			row := projectRowFor(t, m, svc.projects[0].Key)
			if got := strings.Contains(row, "(restricted)"); got != tc.want {
				t.Errorf("the row %q carries the restricted marker: %v, want %v", row, got, tc.want)
			}
			other := projectRowFor(t, m, svc.projects[1].Key)
			if strings.Contains(other, "(restricted)") {
				t.Errorf("an open project is marked restricted: %q", other)
			}
		})
	}
}
