// SPDX-License-Identifier: AGPL-3.0-or-later

package cmd

import (
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

func TestTenantFeatureCommands(t *testing.T) {
	c := newCLI(t)
	c.mustRun("whoami")
	if got := c.mustRun("tenant", "feature", "ls", "~", "-o", "json"); !strings.Contains(got.out, string(core.FeatureTaskAccessLevels)) {
		t.Errorf("the product's flags are not listed: %q", got.out)
	}
	if got := c.mustRun("tenant", "flags", "ls", "default"); !strings.Contains(got.out, "SERVER DEFAULT") {
		t.Errorf("the table has no header:\n%s", got.out)
	}
	if got := c.mustRun("tenant", "feature", "set", "~", "access-levels", "on", "--dry-run", "-o", "json"); !strings.Contains(got.out, "feature_flag.set") {
		t.Errorf("dry run = %s", got.out)
	}
	for _, args := range [][]string{
		{"tenant", "feature", "set", "~", "no-such-flag", "on"},
		{"tenant", "feature", "set", "~", "no-such-flag", "maybe"},
		{"tenant", "feature", "unset", "~", "no-such-flag"},
	} {
		if got := c.run(args...); got.code != core.ExitUsage {
			t.Errorf("tix %s exited %d, want %d\n%s", strings.Join(args, " "), got.code, core.ExitUsage, got.err)
		}
	}
	if got := c.run("tenant", "feature", "ls", "nowhere"); got.code != core.ExitNotFound {
		t.Errorf("an unknown tenant exited %d, want %d\n%s", got.code, core.ExitNotFound, got.err)
	}
}
