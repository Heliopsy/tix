// SPDX-License-Identifier: AGPL-3.0-or-later

package tui

import (
	"slices"
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

func TestDependenciesAreNamedByReference(t *testing.T) {
	deps := []core.Dependency{
		{DependsOn: "01BBBBBBBBBBBBBBBBBBBBBBBB", DependsOnRef: "eng-1", DependsOnTitle: "lay the cable", DependsOnStatus: "doing"},
		{DependsOn: "01CCCCCCCCCCCCCCCCCCCCCCCC"},
	}
	wantLines := []string{"  depends on ENG-1 [doing] lay the cable", "  depends on 01CCCCCCCCCCCCCCCCCCCCCCCC"}
	if got := dependencyLines(deps); !slices.Equal(got, wantLines) {
		t.Errorf("detail lines = %q, want %q", got, wantLines)
	}
	wantRefs := []string{"eng-1", "01CCCCCCCCCCCCCCCCCCCCCCCC"}
	if got := dependencyRefs(deps); !slices.Equal(got, wantRefs) {
		t.Errorf("form offers %q, want %q", got, wantRefs)
	}
}
