// SPDX-License-Identifier: AGPL-3.0-or-later

package cmd

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

func TestAgentAndTokenVisibilityCommands(t *testing.T) {
	c := newCLI(t)
	if got := c.run("actor", "create", "off-bot", "--visibility", "assigned"); got.code != core.ExitUsage {
		t.Errorf("a mode with the flag off exited %d, want %d\n%s", got.code, core.ExitUsage, got.err)
	}
	c.mustRun("tenant", "feature", "set", "~", string(core.FeatureAgentVisibility), "on")
	var agent core.Actor
	got := c.mustRun("actor", "create", "queue-bot", "--visibility", "claimable", "-o", "json")
	if err := json.Unmarshal([]byte(got.out), &agent); err != nil || agent.Visibility != core.VisibilityClaimable {
		t.Fatalf("actor create answered %q (%v)", got.out, err)
	}
	got = c.mustRun("actor", "edit", "queue-bot", "--visibility", "ASSIGNED", "-o", "json")
	if err := json.Unmarshal([]byte(got.out), &agent); err != nil || agent.Visibility != core.VisibilityAssigned {
		t.Fatalf("actor edit answered %q (%v)", got.out, err)
	}
	for _, args := range [][]string{
		{"actor", "edit", "queue-bot"},
		{"actor", "edit", "queue-bot", "--visibility", "mine"},
	} {
		if got := c.run(args...); got.code != core.ExitUsage {
			t.Errorf("%v exited %d, want %d", args, got.code, core.ExitUsage)
		}
	}
	got = c.mustRun("token", "create", "queue", "--actor", "queue-bot", "--visibility", "claimable",
		"--scope", "task:read", "-o", "json")
	if !strings.Contains(got.out, `"visibility": "claimable"`) && !strings.Contains(got.out, `"visibility":"claimable"`) {
		t.Errorf("token create answered %s", got.out)
	}
	if who := c.mustRun("whoami", "-o", "json"); !strings.Contains(who.out, "effective_visibility") {
		t.Errorf("whoami does not report the effective mode:\n%s", who.out)
	}
}
