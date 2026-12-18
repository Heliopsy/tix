// SPDX-License-Identifier: AGPL-3.0-or-later

package output

import (
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

func TestTheWorkflowTableNamesTheStatesANewTaskMayStartIn(t *testing.T) {
	wf := sampleWorkflow()
	wf.Definition.States = append([]core.State{{Key: "triage"}}, wf.Definition.States...)
	tests := []struct {
		name     string
		createIn []string
		want     string
	}{
		{"unset", nil, "│ any "},
		{"set", []string{"todo", "triage"}, "│ triage, todo │"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wf.Definition.CreateIn = tt.createIn
			out := render(t, FormatTable, wf)
			if !strings.Contains(out, "CREATE IN") || !strings.Contains(out, tt.want) {
				t.Errorf("table lacks %q:\n%s", tt.want, out)
			}
		})
	}
}
