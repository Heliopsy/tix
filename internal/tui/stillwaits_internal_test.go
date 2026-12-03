// SPDX-License-Identifier: AGPL-3.0-or-later

package tui

import (
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

func TestRouteSentenceNamesOpenDependenciesAfterAMoveToDone(t *testing.T) {
	cases := []struct {
		name string
		task core.Task
		want string
	}{
		{
			name: "open dependency",
			task: core.Task{Status: "done", OpenDependencies: []core.OpenDependency{{Ref: "default-2", Status: "todo"}}},
			want: "moved DEFAULT-3 from doing to done; DEFAULT-3 is done but still waits on DEFAULT-2 (todo)",
		},
		{
			name: "none open",
			task: core.Task{Status: "done"},
			want: "moved DEFAULT-3 from doing to done",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			task := tc.task
			got := routeSentence("DEFAULT-3", "doing", &core.RouteResult{From: "doing", Route: []string{"done"}, Applied: []string{"done"}, Task: &task})
			if got != tc.want {
				t.Errorf("sentence = %q, want %q", got, tc.want)
			}
		})
	}
}
