// SPDX-License-Identifier: AGPL-3.0-or-later

package cmd

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

func TestAccessExplainCommand(t *testing.T) {
	c := newCLI(t)
	c.mustRun("project", "create", "ops", "Ops")
	c.mustRun("task", "add", "-p", "ops", "rotate keys")
	got := c.mustRun("access", "explain", "ops-1")
	if !strings.HasPrefix(got.out, "ALLOWED:") || !strings.Contains(got.out, "task.read ops-1") {
		t.Errorf("explaining yourself printed:\n%s", got.out)
	}
	var e core.AccessExplanation
	got = c.mustRun("access", "explain", "ops", "--action", "write", "-o", "json")
	if err := json.Unmarshal([]byte(got.out), &e); err != nil || e.Action != "project.write" || e.Target.Kind != "project" {
		t.Fatalf("explaining a project answered %s (%v)", got.out, err)
	}
	if len(e.Factors) == 0 || e.Factors[0].Factor != "feature" {
		t.Errorf("the factors do not open on the flags: %+v", e.Factors)
	}
	if got := c.run("access", "explain", "ops-1", "--action", "fly"); got.code != core.ExitUsage {
		t.Errorf("an unknown action exited %d, want %d", got.code, core.ExitUsage)
	}
	if got := c.run("access", "explain", "nobody-here", "ops-1"); got.code != core.ExitNotFound {
		t.Errorf("an unknown subject exited %d, want %d", got.code, core.ExitNotFound)
	}
	if got := c.run("access", "explain", "ops-99"); got.code != core.ExitNotFound {
		t.Errorf("an unknown task exited %d, want %d", got.code, core.ExitNotFound)
	}
}
