// SPDX-License-Identifier: AGPL-3.0-or-later

package taskio

import (
	"reflect"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

func TestTaskwarriorExportReadsWithNoMapping(t *testing.T) {
	rd, rows := openFixture(t, "taskwarrior.json")
	if rd.Source() != SourceTaskwarrior {
		t.Fatalf("Source = %q, want %q", rd.Source(), SourceTaskwarrior)
	}
	suggest := Suggest(rd.Headers(), rd.Source(), nil)
	for h, want := range map[string]Target{
		"description": TargetTitle, "annotations": TargetBody, "uuid": TargetExternalID,
		"status": TargetStatus, "priority": TargetPriority, "project": TargetTags, "tags": TargetTags,
		"due": TargetDue, "depends": TargetDependsOn, "recur": TargetRecurrence,
		"scheduled": TargetAppendBody, "wait": TargetAppendBody, "until": TargetAppendBody,
		"energy": TargetAppendBody, "id": TargetIgnore, "parent": TargetIgnore, "urgency": TargetIgnore,
		"entry": TargetIgnore, "modified": TargetIgnore, "end": TargetIgnore, "start": TargetIgnore,
		"mask": TargetIgnore, "imask": TargetIgnore,
	} {
		if suggest[h] != want {
			t.Errorf("Suggest[%q] = %q, want %q", h, suggest[h], want)
		}
	}
	m := &Mapping{}
	cols := m.Resolve(rd.Headers(), rd.Source(), nil)
	tests := []struct {
		row        int
		title      string
		status     string
		priority   core.Priority
		tags       []string
		depends    []string
		recurrence string
		skip       bool
	}{
		{row: 0, title: "Renew the passport", status: "pending", priority: core.PriorityHigh, tags: []string{"Home.Papers", "errand", "admin"}},
		{row: 1, title: "Draft the budget", status: "active", priority: core.PriorityNormal,
			depends: []string{"0b9c3a1e-1111-4a11-8a11-000000000001"}},
		{row: 2, title: "Water the plants", status: "completed", priority: core.PriorityLow},
		{row: 3, title: "Old idea", status: "deleted"},
		{row: 4, title: "Plan the trip", status: "waiting",
			depends: []string{"0b9c3a1e-1111-4a11-8a11-000000000001", "0b9c3a1e-1111-4a11-8a11-000000000002"}},
		{row: 5, title: "Take out the bins", status: "recurring", recurrence: "weekly", skip: true},
		{row: 6, title: "Take out the bins", status: "pending", recurrence: "weekly"},
		{row: 7, title: "Review the accounts", status: "pending", recurrence: "every 2 weeks until 2027-12-31"},
	}
	for _, tt := range tests {
		d := m.Draft(rows[tt.row], cols)
		if d.Title != tt.title || d.StatusRaw != tt.status || d.Priority != tt.priority || d.Recurrence != tt.recurrence {
			t.Errorf("row %d: title %q status %q priority %d recurrence %q", tt.row, d.Title, d.StatusRaw, d.Priority, d.Recurrence)
		}
		if !reflect.DeepEqual(d.Tags, tt.tags) || !reflect.DeepEqual(d.DependsOn, tt.depends) {
			t.Errorf("row %d: tags %q depends %q", tt.row, d.Tags, d.DependsOn)
		}
		if (d.Skip != "") != tt.skip {
			t.Errorf("row %d: skip = %q, want skipped %v", tt.row, d.Skip, tt.skip)
		}
		if d.ExternalID == "" || len(d.Errors) > 0 {
			t.Errorf("row %d: external id %q errors %q", tt.row, d.ExternalID, d.Errors)
		}
	}
	first := m.Draft(rows[0], cols)
	if first.Due == nil || !first.Due.Equal(*day(2027, 1, 15, 9, 0)) {
		t.Errorf("due = %v, want 2027-01-15 09:00 UTC", first.Due)
	}
	if want := "- 2026-12-02 10:00 Photos are in the drawer\n- 2026-12-03 11:00 Book the appointment online"; first.Body != want {
		t.Errorf("body = %q, want the annotations as a list %q", first.Body, want)
	}
	if body := m.Draft(rows[4], cols).Body; !strings.Contains(body, "**wait:** 20270120T000000Z") ||
		!strings.Contains(body, "**scheduled:** 20270201T000000Z") {
		t.Errorf("wait and scheduled are not kept in the body: %q", body)
	}
}

func TestTaskwarriorRecurrence(t *testing.T) {
	for _, tc := range []struct{ in, until, want string }{
		{"weekly", "", "weekly"},
		{"daily", "", "daily"},
		{"2wks", "", "every 2 weeks"},
		{"3d", "", "every 3 days"},
		{"P1W", "", "every 1 week"},
		{"monthly", "20270601T000000Z", "monthly until 2027-06-01"},
		{"quarterly", "", "every 3 months"},
		{"biweekly", "", "every 2 weeks"},
		{"fortnight", "", "every 2 weeks"},
		{"annual", "", "yearly"},
		{"weekdays", "", "every week on mon,tue,wed,thu,fri"},
		{"4hrs", "", "4hrs"},
	} {
		got := taskwarriorRecurrence(tc.in, tc.until)
		if got != tc.want {
			t.Errorf("taskwarriorRecurrence(%q, %q) = %q, want %q", tc.in, tc.until, got, tc.want)
		}
		if got != tc.in || tc.in == "weekly" || tc.in == "daily" {
			if _, err := core.NormalizeRecurrence(got); err != nil {
				t.Errorf("%q became %q, which tix refuses: %v", tc.in, got, err)
			}
		}
	}
}

func TestTaskwarriorDetectionNeedsItsRequiredFields(t *testing.T) {
	if got := DetectSource([]string{"uuid", "description", "status", "entry"}); got != SourceTaskwarrior {
		t.Errorf("DetectSource = %q, want taskwarrior", got)
	}
	if got := DetectSource([]string{"uuid", "description", "status"}); got == SourceTaskwarrior {
		t.Error("a file without entry dates was taken for Taskwarrior")
	}
}
