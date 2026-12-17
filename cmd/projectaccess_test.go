// SPDX-License-Identifier: AGPL-3.0-or-later

package cmd

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

// projectAccess runs project access as JSON and decodes it.
func projectAccess(t *testing.T, c *cli, args ...string) core.ProjectAccess {
	t.Helper()
	got := c.mustRun(append([]string{"project", "access", "-o", "json"}, args...)...)
	var access core.ProjectAccess
	if err := json.Unmarshal([]byte(got.out), &access); err != nil {
		t.Fatalf("not json: %v\n%s", err, got.out)
	}
	return access
}

// grantRoles maps each grant's subject to its role.
func grantRoles(a core.ProjectAccess) map[string]core.ProjectRole {
	out := make(map[string]core.ProjectRole, len(a.Grants))
	for _, g := range a.Grants {
		out[g.Subject] = g.Role
	}
	return out
}

// everyScopeToken makes a member with handle and a token acting as them with every
// scope, so what they may do is decided by their roles alone.
func everyScopeToken(t *testing.T, c *cli, handle string) string {
	t.Helper()
	c.mustRun("user", "create", handle+"@example.com", "--handle", handle, "--role", "member")
	got := c.mustRun("token", "create", handle+"s", "--actor", handle, "--scope", "*", "-o", "json")
	var issued core.IssuedToken
	if err := json.Unmarshal([]byte(got.out), &issued); err != nil || issued.Token == "" {
		t.Fatalf("token create: %v\n%s", err, got.out)
	}
	return issued.Token
}

func TestProjectGrantListAndUngrant(t *testing.T) {
	c := newCLI(t)
	c.mustRun("project", "create", "ops", "Operations")
	c.mustRun("user", "create", "bob@example.com", "--handle", "bob", "--role", "member")

	c.mustRun("project", "grant", "ops", "bob", "viewer", "--dry-run")
	if got := projectAccess(t, c, "ops"); len(got.Grants) != 0 {
		t.Fatalf("a dry run granted %v", grantRoles(got))
	}

	steps := []struct {
		args []string
		want map[string]core.ProjectRole
	}{
		{[]string{"grant", "ops", "bob", "member"}, map[string]core.ProjectRole{"bob": core.ProjectRoleMember}},
		{[]string{"grant", "ops", "group:platform", "maintainer"},
			map[string]core.ProjectRole{"bob": core.ProjectRoleMember, "group:platform": core.ProjectRoleMaintainer}},
		{[]string{"grant", "ops", "bob", "viewer"},
			map[string]core.ProjectRole{"bob": core.ProjectRoleViewer, "group:platform": core.ProjectRoleMaintainer}},
		{[]string{"ungrant", "ops", "group:platform", "--dry-run"},
			map[string]core.ProjectRole{"bob": core.ProjectRoleViewer, "group:platform": core.ProjectRoleMaintainer}},
		{[]string{"ungrant", "ops", "group:platform"}, map[string]core.ProjectRole{"bob": core.ProjectRoleViewer}},
		{[]string{"ungrant", "ops", "bob"}, map[string]core.ProjectRole{}},
	}
	for _, step := range steps {
		c.mustRun(append([]string{"project"}, step.args...)...)
		got := grantRoles(projectAccess(t, c, "ops"))
		if len(got) != len(step.want) {
			t.Fatalf("after %v grants are %v, want %v", step.args, got, step.want)
		}
		for subject, role := range step.want {
			if got[subject] != role {
				t.Fatalf("after %v grants are %v, want %v", step.args, got, step.want)
			}
		}
	}

	if got := c.run("project", "ungrant", "ops", "bob"); got.code != core.ExitNotFound {
		t.Fatalf("removing a grant nobody holds exited %d, want %d", got.code, core.ExitNotFound)
	}
}

func TestProjectAccessTable(t *testing.T) {
	c := newCLI(t)
	c.mustRun("project", "create", "ops", "Operations")
	c.mustRun("user", "create", "bob@example.com", "--handle", "bob", "--role", "member")

	if out := c.mustRun("project", "access", "ops").out; !strings.Contains(out, "OPS restricted: no") ||
		!strings.Contains(out, "No grants.") {
		t.Fatalf("an open project with no grants reads:\n%s", out)
	}
	c.mustRun("project", "grant", "ops", "bob", "member")
	c.mustRun("project", "restrict", "ops")
	out := c.mustRun("project", "access", "ops").out
	if !strings.Contains(out, "OPS restricted: yes") {
		t.Fatalf("the restriction is not stated:\n%s", out)
	}
	if got := cellAt(t, out, "SUBJECT", 0); got != "bob" {
		t.Fatalf("SUBJECT of the first grant = %q, want bob\n%s", got, out)
	}
	if got := cellAt(t, out, "ROLE", 0); got != "member" {
		t.Fatalf("ROLE of the first grant = %q, want member\n%s", got, out)
	}
}

func TestProjectRestrictAndUnrestrict(t *testing.T) {
	c := newCLI(t)
	c.mustRun("project", "create", "ops", "Operations")
	c.mustRun("project", "create", "web", "Website")

	c.mustRun("project", "restrict", "ops", "--dry-run")
	if projectAccess(t, c, "ops").Restricted {
		t.Fatal("a dry run restricted the project")
	}

	cases := []struct {
		args []string
		want bool
	}{
		{[]string{"restrict", "ops"}, true},
		{[]string{"restrict", "ops"}, true},
		{[]string{"unrestrict", "ops"}, false},
		{[]string{"unrestrict", "ops"}, false},
	}
	for _, tc := range cases {
		shown := decodeProject(t, c.mustRun(append(append([]string{"project"}, tc.args...), "-o", "json")...).out)
		if shown.Restricted != tc.want {
			t.Fatalf("%v answered restricted=%v, want %v", tc.args, shown.Restricted, tc.want)
		}
		if got := projectAccess(t, c, "ops").Restricted; got != tc.want {
			t.Fatalf("after %v access says restricted=%v, want %v", tc.args, got, tc.want)
		}
	}

	c.mustRun("project", "restrict", "ops")
	table := c.mustRun("project", "ls", "--key", "ops", "--key", "web").out
	rows := map[string]string{}
	for i := range 2 {
		rows[cellAt(t, table, "KEY", i)] = cellAt(t, table, "RESTRICTED", i)
	}
	if rows["OPS"] != "yes" || rows["WEB"] != "no" {
		t.Fatalf("the RESTRICTED column reads %v, want OPS yes and WEB no\n%s", rows, table)
	}
}

func TestProjectAccessRefusals(t *testing.T) {
	c := newCLI(t)
	c.mustRun("project", "create", "ops", "Operations")
	c.mustRun("project", "create", "web", "Website")
	c.mustRun("project", "create", "docs", "Documentation")
	carol := everyScopeToken(t, c, "carol")
	c.mustRun("project", "grant", "web", "carol", "manager")
	c.mustRun("project", "restrict", "ops")

	cases := []struct {
		name string
		args []string
		code int
	}{
		{"unknown project", []string{"project", "access", "missing"}, core.ExitNotFound},
		{"grant on an unknown project", []string{"project", "grant", "missing", "carol", "member"}, core.ExitNotFound},
		{"invalid role", []string{"project", "grant", "web", "carol", "boss"}, core.ExitUsage},
		{"invalid group subject", []string{"project", "grant", "web", "group:", "member"}, core.ExitUsage},
		{"unknown handle", []string{"project", "grant", "web", "nobody", "member"}, core.ExitNotFound},
		{"hidden project", []string{"--token", carol, "project", "access", "ops"}, core.ExitNotFound},
		{"grant on a hidden project", []string{"--token", carol, "project", "grant", "ops", "carol", "manager"}, core.ExitNotFound},
		{"restrict a hidden project", []string{"--token", carol, "project", "unrestrict", "ops"}, core.ExitNotFound},
		{"non-manager reads", []string{"--token", carol, "project", "access", "docs"}, core.ExitPermission},
		{"non-manager grants", []string{"--token", carol, "project", "grant", "docs", "carol", "manager"}, core.ExitPermission},
		{"non-manager ungrants", []string{"--token", carol, "project", "ungrant", "docs", "carol"}, core.ExitPermission},
		{"non-manager restricts", []string{"--token", carol, "project", "restrict", "docs"}, core.ExitPermission},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := c.run(tc.args...); got.code != tc.code {
				t.Fatalf("tix %s exited %d (%s), want %d", strings.Join(tc.args, " "), got.code, got.err, tc.code)
			}
		})
	}

	if got := grantRoles(projectAccess(t, c, "docs")); len(got) != 0 {
		t.Fatalf("a refused grant was written: %v", got)
	}
	if projectAccess(t, c, "docs").Restricted {
		t.Fatal("a refused restrict was written")
	}
	if got := grantRoles(projectAccess(t, c, "web")); got["carol"] != core.ProjectRoleManager || len(got) != 1 {
		t.Fatalf("web's grants are %v after the refusals, want carol as manager alone", got)
	}

	c.mustRun("user", "create", "bob@example.com", "--handle", "bob", "--role", "member")
	c.mustRun("--token", carol, "project", "grant", "web", "bob", "viewer")
	if got := grantRoles(projectAccess(t, c, "web")); got["bob"] != core.ProjectRoleViewer {
		t.Fatalf("a manager of web could not grant on it: %v", got)
	}
}

// cellAt reads the named column of one data row of a boxed table, counting
// rows from zero below the header.
func cellAt(t *testing.T, rendered, column string, row int) string {
	t.Helper()
	var rows [][]string
	for _, line := range strings.Split(rendered, "\n") {
		if !strings.HasPrefix(line, "│") {
			continue
		}
		var cells []string
		for _, c := range strings.Split(strings.Trim(line, "│"), "│") {
			cells = append(cells, strings.TrimSpace(c))
		}
		rows = append(rows, cells)
	}
	if len(rows) < row+2 {
		t.Fatalf("no data row %d in:\n%s", row, rendered)
	}
	for i, name := range rows[0] {
		if name == column {
			return rows[row+1][i]
		}
	}
	t.Fatalf("no column %q in header %v", column, rows[0])
	return ""
}
