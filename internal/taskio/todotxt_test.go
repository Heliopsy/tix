// SPDX-License-Identifier: AGPL-3.0-or-later

package taskio

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/heliopsy/tix/internal/core"
)

func TestTodoTxtLines(t *testing.T) {
	tests := []struct {
		line       string
		title      string
		status     string
		priority   core.Priority
		tags       []string
		due        *time.Time
		recurrence string
		body       []string
	}{
		{line: "(A) Thank Mom for the meatballs @phone", title: "Thank Mom for the meatballs",
			priority: core.PriorityHighest, tags: []string{"phone"}},
		{line: "(B) 2026-11-30 Schedule Goodwill pickup +GarageSale @phone due:2026-12-20",
			title: "Schedule Goodwill pickup", priority: core.PriorityHigh, tags: []string{"GarageSale", "phone"},
			due: day(2026, 12, 20, 0, 0), body: []string{"**created:** 2026-11-30"}},
		{line: "Post signs around the neighborhood +GarageSale t:2026-12-10 rec:+1w",
			title: "Post signs around the neighborhood", tags: []string{"GarageSale"}, recurrence: "every 1 week",
			body: []string{"**t:** 2026-12-10"}},
		{line: "x 2026-12-05 2026-12-01 Review the pull request +TodoTxtTouch @github pri:C",
			title: "Review the pull request", status: "done", priority: core.PriorityNormal,
			tags: []string{"TodoTxtTouch", "github"}, body: []string{"**completed:** 2026-12-05", "**created:** 2026-12-01"}},
		{line: "x (A) pay water bill", title: "pay water bill", status: "done", priority: core.PriorityHighest},
		{line: "Email SoAndSo at soandso@example.com about 2+2 http://example.com",
			title: "Email SoAndSo at soandso@example.com about 2+2 http://example.com"},
		{line: "Really gotta call Mom (A) @someday", title: "Really gotta call Mom (A)", tags: []string{"someday"}},
		{line: "(b) Get back to the boss", title: "(b) Get back to the boss"},
		{line: "xylophone lesson", title: "xylophone lesson"},
		{line: "X 2012-01-01 Make resolutions", title: "X 2012-01-01 Make resolutions"},
		{line: "Water plants rec:3d", title: "Water plants", recurrence: "every 3 days after done"},
		{line: "@GroceryStore pies", title: "pies", tags: []string{"GroceryStore"}},
		{line: "Call the bank at 10:30 ref:A-12", title: "Call the bank at 10:30", body: []string{"**ref:** A-12"}},
	}
	for _, tt := range tests {
		d := TodoTxtDraft(1, tt.line)
		if d.Title != tt.title || d.StatusRaw != tt.status || d.Priority != tt.priority || d.Recurrence != tt.recurrence {
			t.Errorf("%q: title %q status %q priority %d recurrence %q", tt.line, d.Title, d.StatusRaw, d.Priority, d.Recurrence)
		}
		if !reflect.DeepEqual(d.Tags, tt.tags) || !reflect.DeepEqual(d.Due, tt.due) || d.Assignee != "" {
			t.Errorf("%q: tags %q due %v assignee %q", tt.line, d.Tags, d.Due, d.Assignee)
		}
		if got := strings.Join(tt.body, "\n\n"); d.Body != got {
			t.Errorf("%q: body %q, want %q", tt.line, d.Body, got)
		}
		if len(d.Errors) > 0 {
			t.Errorf("%q: errors %q", tt.line, d.Errors)
		}
	}
}

func TestTodoTxtRefusesWhatItCannotRead(t *testing.T) {
	for _, line := range []string{"Pay rent due:someday", "Stretch rec:2h", "(A) @phone +home"} {
		if d := TodoTxtDraft(1, line); len(d.Errors) == 0 {
			t.Errorf("%q read without an error: %+v", line, d)
		}
	}
}

func TestTodoTxtFixtureReadsEveryTask(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "todo.txt"))
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for i, line := range strings.Split(string(raw), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		n++
		if d := TodoTxtDraft(i+1, line); len(d.Errors) > 0 || d.Title == "" {
			t.Errorf("line %d: %+v", i+1, d)
		}
	}
	if n != 6 {
		t.Errorf("fixture holds %d tasks, want 6", n)
	}
}
