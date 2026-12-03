// SPDX-License-Identifier: AGPL-3.0-or-later

package tui

import (
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

func TestTransitionNoteNamesEveryRule(t *testing.T) {
	cases := []struct {
		tr   core.Transition
		want string
	}{
		{core.Transition{From: "doing", To: "done"}, "doing -> done"},
		{core.Transition{From: "doing", To: "done", RequiresDependenciesDone: true}, "doing -> done (requires done dependencies)"},
		{core.Transition{From: "doing", To: "done", RequiresComment: true, RequiresDependenciesDone: true},
			"doing -> done (requires a comment and done dependencies)"},
	}
	for _, tc := range cases {
		if got := transitionNote(tc.tr); got != tc.want {
			t.Errorf("transitionNote(%+v) = %q, want %q", tc.tr, got, tc.want)
		}
	}
}
