// SPDX-License-Identifier: AGPL-3.0-or-later

package output

import (
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

func TestDependencyRowsNameTasksByReference(t *testing.T) {
	deps := []core.Dependency{
		{TaskID: "01AAAAAAAAAAAAAAAAAAAAAAAA", DependsOn: "01BBBBBBBBBBBBBBBBBBBBBBBB", Ref: "eng-3",
			DependsOnRef: "eng-1", DependsOnTitle: "lay the cable", DependsOnStatus: "doing", DependsOnOpen: true},
		{TaskID: "01AAAAAAAAAAAAAAAAAAAAAAAA", DependsOn: "01CCCCCCCCCCCCCCCCCCCCCCCC"},
	}
	rendered := render(t, FormatTable, deps)
	cases := []struct {
		column string
		row    int
		want   string
	}{
		{"TASK", 0, "ENG-3"},
		{"DEPENDS ON", 0, "ENG-1"},
		{"TITLE", 0, "lay the cable"},
		{"STATUS", 0, "doing"},
		{"OPEN", 0, "yes"},
		{"DEPENDS ON", 1, "01CCCCCCCCCCCCCCCCCCCCCCCC"},
		{"OPEN", 1, "no"},
	}
	for _, tc := range cases {
		if got := cellAt(t, rendered, tc.column, tc.row); got != tc.want {
			t.Errorf("%s of row %d = %q, want %q", tc.column, tc.row, got, tc.want)
		}
	}
}
