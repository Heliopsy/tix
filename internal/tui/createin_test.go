// SPDX-License-Identifier: AGPL-3.0-or-later

package tui

import (
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

func TestTheProjectViewSaysWhereNewTasksStart(t *testing.T) {
	def := *testWorkflow()
	tests := []struct {
		name     string
		createIn []string
		want     string
	}{
		{"unset says nothing", nil, ""},
		{"set lists them", []string{"todo"}, "new tasks in  todo"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			def.CreateIn = tt.createIn
			var text []string
			for _, l := range workflowLines(ProjectState{Workflow: &core.Workflow{Key: "default", Definition: def}}) {
				text = append(text, l.Text)
			}
			got := strings.Join(text, "\n")
			if tt.want == "" && strings.Contains(got, "new tasks in") || tt.want != "" && !strings.Contains(got, tt.want) {
				t.Errorf("workflow lines, want %q:\n%s", tt.want, got)
			}
		})
	}
}

func TestTheNewTaskPromptFlagsAStateTheWorkflowStartsNoTaskIn(t *testing.T) {
	m := boardModel(t)
	m.workflow.CreateIn = []string{"todo"}
	m.svc = newFakeService()
	m, _ = m.reduce(pressKey("n"))
	tests := []struct {
		line    string
		flagged bool
	}{
		{"Fix login status:doing", true},
		{"Fix login status:todo", false},
		{"Fix login +web status:doing", false},
	}
	for _, tt := range tests {
		m.input.SetValue(tt.line)
		rows := strings.Join(m.promptPanel().Rows, "\n")
		if got := strings.Contains(rows, "new tasks in infra start in todo"); got != tt.flagged {
			t.Errorf("%q: flagged %v, want %v:\n%s", tt.line, got, tt.flagged, rows)
		}
	}
}
