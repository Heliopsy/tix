// SPDX-License-Identifier: AGPL-3.0-or-later

package tui

import (
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

// inRun marks an entry as one of a run the server folded.
func inRun(e core.AuditEntry, run core.AuditRun) core.AuditEntry {
	d := *e.Display
	d.Run = &run
	e.Display = &d
	return e
}

// linesWith are the body's lines that hold text.
func linesWith(t *testing.T, m Model, text string) []string {
	t.Helper()
	var out []string
	for _, l := range strings.Split(activityBody(t, m), "\n") {
		if strings.Contains(l, text) {
			out = append(out, l)
		}
	}
	return out
}

// The entries the server marks as one run are one row with the run's
// sentence and how many entries it holds, as the web words it; enter shows
// each entry under it and folds them again.
func TestActivityFoldsARunIntoOneCountedRow(t *testing.T) {
	run := core.AuditRun{Count: 3, FirstSeq: 3, LastSeq: 5, Summary: "ada updated INFRA-1 3 times"}
	m, svc := loggedActivity(t,
		inRun(loggedEntry(3, "ada", "updated the title on INFRA-1"), run),
		inRun(loggedEntry(4, "ada", "updated the priority on INFRA-1"), run),
		inRun(loggedEntry(5, "ada", "updated the due date on INFRA-1"), run),
		loggedEntry(6, "raj", "claimed INFRA-1"))
	if got := svc.auditFilter[0]; !got.Fold {
		t.Errorf("the read did not ask the server to fold: %+v", got)
	}
	if n := m.activityLen(); n != 2 {
		t.Fatalf("the view draws %d rows, want the run and the claim", n)
	}
	head := linesWith(t, m, "updated INFRA-1 3 times")
	if len(head) != 1 || !strings.Contains(head[0], "▸ updated INFRA-1 3 times") || !strings.Contains(head[0], "3 entries") {
		t.Fatalf("the run is not one counted row:\n%s", activityBody(t, m))
	}
	if lines := linesWith(t, m, "updated the priority"); len(lines) != 0 {
		t.Errorf("a folded run draws its entries:\n%s", activityBody(t, m))
	}

	m, _ = m.reduce(pressKey("up"))
	m, _ = m.reduce(pressKey("enter"))
	if n := m.activityLen(); n != 5 {
		t.Fatalf("an open run draws %d rows, want the run, its 3 entries and the claim", n)
	}
	if lines := linesWith(t, m, "▾ updated INFRA-1 3 times"); len(lines) != 1 {
		t.Errorf("the open run's row does not say it is open:\n%s", activityBody(t, m))
	}
	for _, each := range []string{"· updated the title", "· updated the priority", "· updated the due date"} {
		if lines := linesWith(t, m, each); len(lines) != 1 {
			t.Errorf("the open run does not draw %q under it:\n%s", each, activityBody(t, m))
		}
	}

	m, _ = m.reduce(pressKey("down"))
	m, _ = m.reduce(pressKey("enter"))
	if n := m.activityLen(); n != 2 || m.activitySel != 0 {
		t.Errorf("enter on an entry of the run left %d rows and the selection on %d, want the run folded and selected",
			n, m.activitySel)
	}
}

// A newest page read again can make a run of an entry already held, and the
// entries held take the page's words, so the row counts what the run holds now.
func TestActivityRunGrowsWhenTheNewestPageIsReadAgain(t *testing.T) {
	m, _ := loggedActivity(t, loggedEntry(3, "raj", "claimed INFRA-1"),
		loggedEntry(4, "ada", "updated the title on INFRA-1"))
	two := core.AuditRun{Count: 2, FirstSeq: 4, LastSeq: 5, Summary: "ada updated INFRA-1 twice"}
	m = m.appendActivity([]core.AuditEntry{
		loggedEntry(3, "raj", "claimed INFRA-1"),
		inRun(loggedEntry(4, "ada", "updated the title on INFRA-1"), two),
		inRun(loggedEntry(5, "ada", "updated the priority on INFRA-1"), two),
	}, "")
	if n := m.activityLen(); n != 2 {
		t.Fatalf("the view draws %d rows, want the claim and the new run:\n%s", n, activityBody(t, m))
	}
	if lines := linesWith(t, m, "updated INFRA-1 twice"); len(lines) != 1 || !strings.Contains(lines[0], "2 entries") {
		t.Errorf("the new run does not count 2 entries:\n%s", activityBody(t, m))
	}
	if m.activitySel != 1 {
		t.Errorf("selection = %d, want the newest row followed", m.activitySel)
	}
}
