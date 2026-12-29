// SPDX-License-Identifier: AGPL-3.0-or-later

package output

import (
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

func TestFeatureTableSaysWhereEachValueComesFrom(t *testing.T) {
	on := true
	features := []core.TenantFeature{
		core.ResolveFeature(core.FeatureFlag{Name: "quiet", Description: "Stays off.", Stage: core.FeatureBeta}, nil, nil),
		{FeatureFlag: core.FeatureFlag{Name: "loud", Description: "Turned on here.", Stage: core.FeatureStable},
			Enabled: true, Source: core.FeatureFromTenant, Override: &on},
	}
	out := render(t, FormatTable, features)
	if !strings.Contains(out, "SERVER DEFAULT") {
		t.Fatalf("no header:\n%s", out)
	}
	rowOf := func(name string) string {
		for _, l := range strings.Split(out, "\n") {
			if strings.Contains(l, " "+name+" ") {
				return l
			}
		}
		t.Fatalf("no row for %s:\n%s", name, out)
		return ""
	}
	for name, want := range map[string][]string{
		"quiet": {"beta", " off ", "default", "Stays off."},
		"loud":  {"stable", " on ", "tenant", "Turned on here."},
	} {
		row := rowOf(name)
		for _, cell := range want {
			if !strings.Contains(row, cell) {
				t.Errorf("%s row lacks %q: %s", name, cell, row)
			}
		}
	}
	if single := render(t, FormatTable, &features[1]); !strings.Contains(single, "loud") {
		t.Errorf("one flag:\n%s", single)
	}
}
