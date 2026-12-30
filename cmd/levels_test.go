// SPDX-License-Identifier: AGPL-3.0-or-later

package cmd

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/heliopsy/tix/internal/core"
)

func TestTaskLevelCommands(t *testing.T) {
	c := newCLI(t)
	c.mustRun("task", "add", "first")
	if got := c.run("task", "level", "default-1", "internal"); got.code != core.ExitUsage {
		t.Errorf("a level with the flag off exited %d, want %d\n%s", got.code, core.ExitUsage, got.err)
	}
	c.mustRun("tenant", "feature", "set", "~", string(core.FeatureTaskAccessLevels), "on")
	if got := c.run("task", "level", "default-1", "secret"); got.code != core.ExitUsage {
		t.Errorf("a level off the scale exited %d, want %d", got.code, core.ExitUsage)
	}
	got := c.mustRun("task", "level", "default-1", "confidential", "-o", "json")
	var task core.Task
	if err := json.Unmarshal([]byte(got.out), &task); err != nil || task.Level != core.LevelConfidential {
		t.Fatalf("task level answered %q (%v)", got.out, err)
	}
	c.mustRun("task", "add", "second", "--level", "restricted")
	listed := c.mustRun("task", "ls", "--level", "restricted", "-o", "json")
	if !strings.Contains(listed.out, `"second"`) || strings.Contains(listed.out, `"first"`) {
		t.Errorf("--level restricted listed %s", listed.out)
	}
	if got := c.mustRun("task", "level", "default-1", "public", "--dry-run", "-o", "json"); !strings.Contains(got.out, "task.level") {
		t.Errorf("dry run = %s", got.out)
	}
	if got := c.mustRun("member", "ceiling", "~", "none", "--dry-run", "-o", "json"); !strings.Contains(got.out, "member.ceiling") {
		t.Errorf("member ceiling dry run = %s", got.out)
	}
}

func TestRoleMapTakesALevel(t *testing.T) {
	cmd := &cobra.Command{}
	roles, ceilings, err := roleMapping(cmd, []string{"eng=member:internal", "admins=admin"})
	if err != nil {
		t.Fatal(err)
	}
	if roles["eng"] != core.RoleMember || roles["admins"] != core.RoleAdmin || ceilings["eng"] != core.LevelInternal ||
		len(ceilings) != 1 {
		t.Errorf("roles %v, ceilings %v", roles, ceilings)
	}
	if _, _, err := roleMapping(cmd, []string{"eng=member:secret"}); err == nil {
		t.Error("a level off the scale was accepted")
	}
}
