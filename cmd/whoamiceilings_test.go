// SPDX-License-Identifier: AGPL-3.0-or-later

package cmd

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

func TestWhoAmIPrintsTheCeilings(t *testing.T) {
	c := newCLI(t)
	if who := c.mustRun("whoami", "-o", "json"); strings.Contains(who.out, `"ceilings"`) {
		t.Errorf("whoami reports ceilings with levels off:\n%s", who.out)
	}
	c.mustRun("tenant", "feature", "set", "~", string(core.FeatureTaskAccessLevels), "on")
	var who struct {
		Ceilings *core.LevelCeilingReport `json:"ceilings"`
	}
	got := c.mustRun("whoami", "-o", "json")
	if err := json.Unmarshal([]byte(got.out), &who); err != nil || who.Ceilings == nil || who.Ceilings.Default != core.LevelRestricted {
		t.Fatalf("whoami -o json does not carry the ceilings: %s (%v)", got.out, err)
	}
	if table := c.mustRun("whoami"); !strings.Contains(table.out, "ceiling") {
		t.Errorf("whoami does not show the ceiling:\n%s", table.out)
	}
}
