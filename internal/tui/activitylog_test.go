// SPDX-License-Identifier: AGPL-3.0-or-later

package tui

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/heliopsy/tix/internal/core"
)

// loggedEntry is a stored entry as the service returns it with display on.
func loggedEntry(seq int64, actor, summary string) core.AuditEntry {
	return core.AuditEntry{
		Seq: seq, ActorID: "a-" + actor, Action: "task.update", SubjectType: "task", SubjectID: "t1",
		Source: core.SourceWeb, Via: core.Via{Kind: core.ViaWeb},
		OccurredAt: time.Date(2025, 12, 30, 9, 0, 0, 0, time.UTC),
		Display: &core.AuditDisplay{
			Summary: actor + " " + summary,
			Actor:   &core.AuditActor{ID: "a-" + actor, Name: actor, Handle: actor},
			Project: &core.AuditProject{ID: "p1", Key: "infra", Name: "Infrastructure"},
			Task:    &core.AuditTask{ID: "t1", Ref: "INFRA-1", Title: "Rotate keys"},
		},
	}
}

// newestFirst is a page of entries in the order the service returns them.
func newestFirst(entries ...core.AuditEntry) []core.AuditEntry {
	out := slices.Clone(entries)
	slices.Reverse(out)
	return out
}

// settle runs the reads an activity command asked for and installs their
// answers, the way the runtime would, ignoring anything else the command did.
func settle(t *testing.T, m Model, cmd tea.Cmd) Model {
	t.Helper()
	if cmd == nil {
		return m
	}
	switch msg := cmd().(type) {
	case tea.BatchMsg:
		for _, c := range msg {
			m = settle(t, m, c)
		}
	case activityPageMsg, activityFacetsMsg:
		m, cmd = m.reduce(msg)
		return settle(t, m, cmd)
	}
	return m
}

// loggedActivity opens the activity view from the board over a scripted log.
func loggedActivity(t *testing.T, entries ...core.AuditEntry) (Model, *fakeService) {
	t.Helper()
	m := boardModel(t)
	svc := newFakeService()
	svc.audit = newestFirst(entries...)
	m.svc = svc
	m, cmd := m.reduce(pressKey("v"))
	if m.view != viewActivity {
		t.Fatalf("v opened %q, want activity", m.viewName())
	}
	return settle(t, m, cmd), svc
}

// activityBody is the body of the frame between the title bar and the status
// bar, so an assertion cannot be met by the title or the footer.
func activityBody(t *testing.T, m Model) string {
	t.Helper()
	lines := strings.Split(stripANSI(m.Frame()), "\n")
	if len(lines) < 4 {
		t.Fatalf("the frame is too short to hold a body:\n%s", m.Frame())
	}
	return strings.Join(lines[1:len(lines)-2], "\n")
}

func TestActivityReadsTheStoredLogScopedToTheOpenBoard(t *testing.T) {
	m, svc := loggedActivity(t, loggedEntry(3, "ada", "updated the title on INFRA-1"),
		loggedEntry(4, "raj", "claimed INFRA-1"))
	if len(svc.auditFilter) != 1 {
		t.Fatalf("opening made %d audit reads, want 1", len(svc.auditFilter))
	}
	got := svc.auditFilter[0]
	if got.Expr != "project:INFRA" || !got.Display {
		t.Errorf("the read asked for %q with display %v, want project:INFRA with display", got.Expr, got.Display)
	}
	if got.Page.Sort != "seq" || got.Page.Direction != core.Descending || got.Page.Limit != activityPage {
		t.Errorf("the read asked for page %+v, want the newest %d first", got.Page, activityPage)
	}
	body := activityBody(t, m)
	ada, raj := strings.Index(body, "updated the title on INFRA-1"), strings.Index(body, "claimed INFRA-1")
	if ada < 0 || raj < 0 || ada > raj {
		t.Fatalf("the rows are missing or not oldest first:\n%s", body)
	}
	if !strings.Contains(body, "project:• INFRA") {
		t.Errorf("the heading does not show the project term:\n%s", body)
	}
	if m.activitySel != 1 {
		t.Errorf("selection = %d, want the newest row", m.activitySel)
	}
}

func TestActivityRowsReadLikeTheWeb(t *testing.T) {
	m, _ := loggedActivity(t, loggedEntry(3, "ada", "updated the title on INFRA-1"))
	var row string
	for _, l := range strings.Split(activityBody(t, m), "\n") {
		if strings.Contains(l, "updated the title") {
			row = l
		}
	}
	when := m.activityWhen(m.actLog.entries[0].OccurredAt)
	if !strings.Contains(when, "12-30") {
		t.Errorf("an entry from another day reads %q, without its day", when)
	}
	for _, want := range []string{when, "ada", "• INFRA", "web"} {
		if !strings.Contains(row, want) {
			t.Errorf("row %q does not carry %q", row, want)
		}
	}
	if strings.Contains(row, "ada updated") {
		t.Errorf("row %q repeats the actor inside the sentence", row)
	}
	body := activityBody(t, m)
	for _, want := range []string{"Task update", "#3", "Rotate keys", "by ada", "via web"} {
		if !strings.Contains(body, want) {
			t.Errorf("the selected entry's detail does not carry %q:\n%s", want, body)
		}
	}
}

func TestActivityFromATaskScopesToTheTask(t *testing.T) {
	m := boardModel(t)
	svc := newFakeService()
	m.svc = svc
	m.detail = &detailMsg{task: core.Task{ID: "t1", Ref: "infra-1"}}
	m.view = viewDetail
	m, cmd := m.reduce(pressKey("v"))
	settle(t, m, cmd)
	if len(svc.auditFilter) != 1 || svc.auditFilter[0].Expr != "task:INFRA-1" {
		t.Fatalf("opening from a task read %+v, want task:INFRA-1", svc.auditFilter)
	}
}

func TestTheStoredLogTakesEveryTermTheServerAnswers(t *testing.T) {
	for _, expr := range []string{"project:WEB", "task:INFRA-2", "since:7d until:2026-01-31", "source:web", "-actor:@raj"} {
		t.Run(expr, func(t *testing.T) {
			m, svc := loggedActivity(t, loggedEntry(1, "ada", "claimed INFRA-1"))
			m, _ = m.reduce(pressKey("/"))
			m.input.SetValue("")
			m = typeText(m, expr)
			m, cmd := m.reduce(pressKey("enter"))
			if m.activityFilterErr != "" {
				t.Fatalf("%q was refused: %s", expr, m.activityFilterErr)
			}
			settle(t, m, cmd)
			if last := svc.auditFilter[len(svc.auditFilter)-1]; last.Expr != expr {
				t.Fatalf("the server was asked for %q, want %q", last.Expr, expr)
			}
		})
	}
}

func TestABadExpressionIsNotSentAndKeepsTheFilter(t *testing.T) {
	m, svc := loggedActivity(t, loggedEntry(1, "ada", "claimed INFRA-1"))
	m, _ = m.reduce(pressKey("/"))
	m = typeText(m, " nonsense:1")
	m, cmd := m.reduce(pressKey("enter"))
	if m.activityFilterErr == "" || cmd != nil {
		t.Fatalf("an unknown key was accepted (err %q, cmd %v)", m.activityFilterErr, cmd)
	}
	if len(svc.auditFilter) != 1 || m.activityFilterText != "project:INFRA" {
		t.Fatalf("the bad expression reached the server or replaced the filter: %d reads, %q",
			len(svc.auditFilter), m.activityFilterText)
	}
}

func TestAServerRefusalIsShownInTheView(t *testing.T) {
	m := boardModel(t)
	svc := newFakeService()
	svc.auditErr = core.NotFound("no project with key or id %q", "NOPE")
	m.svc = svc
	m, cmd := m.reduce(pressKey("v"))
	m = settle(t, m, cmd)
	if body := activityBody(t, m); !strings.Contains(body, "could not be read") || !strings.Contains(body, "NOPE") {
		t.Fatalf("the refusal is not drawn:\n%s", body)
	}
}

func TestALiveEventReadsTheNewEntriesIn(t *testing.T) {
	m, svc := loggedActivity(t, loggedEntry(1, "ada", "claimed INFRA-1"))
	svc.audit = newestFirst(loggedEntry(1, "ada", "claimed INFRA-1"), loggedEntry(2, "raj", "moved INFRA-1"))
	e := taskEvent(50, "raj")
	e.ProjectID = "p1"
	m, cmd := m.reduce(eventMsg{event: e, gen: m.gen})
	m = settle(t, m, cmd)
	if len(svc.auditFilter) != 2 {
		t.Fatalf("a matching event made %d reads in all, want a second read", len(svc.auditFilter))
	}
	if got := len(m.actLog.entries); got != 2 || m.actLog.entries[1].Seq != 2 {
		t.Fatalf("the log holds %+v, want the new entry appended once", m.actLog.entries)
	}
	if m.activitySel != 1 {
		t.Fatalf("selection = %d, want it to follow the new entry", m.activitySel)
	}
}

func TestAnEventTheFilterExcludesReadsNothing(t *testing.T) {
	m, svc := loggedActivity(t, loggedEntry(1, "ada", "claimed INFRA-1"))
	other := taskEvent(51, "raj")
	other.ProjectID = "p9"
	m.projects = []core.Project{{ID: "p1", Key: "infra"}, {ID: "p9", Key: "web"}}
	m, cmd := m.reduce(eventMsg{event: other, gen: m.gen})
	m = settle(t, m, cmd)
	project := projectEvent(52, "raj")
	project.ProjectID = "p1"
	m, _ = m.reduce(pressKey("/"))
	m = typeText(m, " -kind:project")
	m, cmd = m.reduce(pressKey("enter"))
	m = settle(t, m, cmd)
	reads := len(svc.auditFilter)
	m, cmd = m.reduce(eventMsg{event: project, gen: m.gen})
	settle(t, m, cmd)
	if len(svc.auditFilter) != reads || reads != 2 {
		t.Fatalf("events the filter rules out made reads: %d in all, want 2", len(svc.auditFilter))
	}
}

func TestPausingHoldsTheReadUntilResumed(t *testing.T) {
	m, svc := loggedActivity(t, loggedEntry(1, "ada", "claimed INFRA-1"))
	m, _ = m.reduce(tea.KeyPressMsg{Code: tea.KeySpace})
	m, cmd := m.reduce(eventMsg{event: taskEvent(60, "raj"), gen: m.gen})
	m = settle(t, m, cmd)
	if len(svc.auditFilter) != 1 || !strings.Contains(m.titleBar(), "paused, 1 new") {
		t.Fatalf("a paused view read %d times and titled %q", len(svc.auditFilter), m.titleBar())
	}
	m, cmd = m.reduce(tea.KeyPressMsg{Code: tea.KeySpace})
	settle(t, m, cmd)
	if len(svc.auditFilter) != 2 {
		t.Fatalf("resuming made %d reads in all, want the held read", len(svc.auditFilter))
	}
}

func TestReachingTheTopReadsTheOlderPage(t *testing.T) {
	m := boardModel(t)
	svc := newFakeService()
	svc.audit = newestFirst(loggedEntry(10, "ada", "claimed INFRA-1"), loggedEntry(11, "ada", "moved INFRA-1"))
	svc.auditCursor = "c-older"
	m.svc = svc
	m, cmd := m.reduce(pressKey("v"))
	m = settle(t, m, cmd)

	svc.audit = newestFirst(loggedEntry(8, "raj", "created INFRA-1"), loggedEntry(9, "raj", "tagged INFRA-1"))
	svc.auditCursor = ""
	m, cmd = m.reduce(pressKey("g"))
	if !m.actLog.backward || !strings.Contains(activityBody(t, m), "loading older") {
		t.Fatalf("reaching the top did not say it is reading the older page:\n%s", activityBody(t, m))
	}
	m = settle(t, m, cmd)
	if last := svc.auditFilter[len(svc.auditFilter)-1]; last.Page.Cursor != "c-older" {
		t.Fatalf("the older read used cursor %q", last.Page.Cursor)
	}
	var seqs []int64
	for _, e := range m.actLog.entries {
		seqs = append(seqs, e.Seq)
	}
	if !slices.Equal(seqs, []int64{8, 9, 10, 11}) {
		t.Fatalf("the log holds %v, want the older page above", seqs)
	}
	if m.activitySel != 2 {
		t.Fatalf("selection = %d, want it still on entry 10", m.activitySel)
	}
	if !strings.Contains(activityBody(t, m), "start of the log") {
		t.Fatalf("the start of the log is not marked:\n%s", activityBody(t, m))
	}
}

func TestAPageForAnOldFilterIsDropped(t *testing.T) {
	m, _ := loggedActivity(t, loggedEntry(1, "ada", "claimed INFRA-1"))
	m, _ = m.reduce(activityPageMsg{gen: m.actLog.gen - 1, entries: []core.AuditEntry{loggedEntry(99, "x", "y")}})
	if len(m.actLog.entries) != 1 {
		t.Fatalf("a page read for an older filter was mixed in: %+v", m.actLog.entries)
	}
}

func TestTheCopyKeyCopiesTheSelectedStoredEntry(t *testing.T) {
	m, _ := loggedActivity(t, loggedEntry(1, "ada", "claimed INFRA-1"), loggedEntry(2, "raj", "moved INFRA-1"))
	m, _ = m.reduce(pressKey("k"))
	_, cmd := m.reduce(pressKey("^"))
	var e core.AuditEntry
	if err := json.Unmarshal([]byte(clipboardText(t, cmd)), &e); err != nil || e.Seq != 1 || e.Display == nil {
		t.Fatalf("copied %+v (%v), want entry 1 with its display", e, err)
	}
}

func TestAReaderWhoMayNotReadTheLogKeepsTheTail(t *testing.T) {
	m := boardModel(t)
	svc := newFakeService()
	m.svc = svc
	m.allowed["ListAudit"] = false
	m, cmd := m.reduce(pressKey("v"))
	settle(t, m, cmd)
	if len(svc.auditFilter) != 0 || m.readsActivityLog() {
		t.Fatalf("a reader without audit:read had the log read %d times", len(svc.auditFilter))
	}
}

func TestActivityCompletions(t *testing.T) {
	vocab := ActivityVocabulary{"kind": {"task", "tag", "comment"}, "actor": {"me", "@ada"}, "action": {"task.*", "task.create"}}
	for _, tc := range []struct {
		value string
		want  []string
	}{
		{"ki", []string{"kind:"}},
		{"kind:ta", []string{"kind:task", "kind:tag"}},
		{"kind:task -kind:c", []string{"kind:task -kind:comment"}},
		{"actor:a", []string{"actor:ada"}},
		{"actor:@", []string{"actor:@ada"}},
		{"type:task.", []string{"type:task.*", "type:task.create"}},
		{"kind:task", nil},
		{`"two words`, nil},
	} {
		if got := ActivityCompletions(tc.value, vocab); !slices.Equal(got, tc.want) {
			t.Errorf("ActivityCompletions(%q) = %q, want %q", tc.value, got, tc.want)
		}
	}
}

func TestTheFilterBarCompletesFromTheFacets(t *testing.T) {
	m := boardModel(t)
	svc := newFakeService()
	svc.facets = &core.AuditFacets{Actors: []core.AuditActor{{ID: "a1", Name: "ada", Handle: "ada"}}}
	m.svc = svc
	m, cmd := m.reduce(pressKey("v"))
	m = settle(t, m, cmd)
	m, _ = m.reduce(pressKey("/"))
	m.input.SetValue("")
	m = typeText(m, "actor:@a")
	if panel := stripANSI(strings.Join(m.inputPanel(), "\n")); !strings.Contains(panel, "actor:@ada") ||
		!strings.Contains(panel, "tab completes") {
		t.Fatalf("the filter bar does not offer the actor from the facets:\n%s", panel)
	}
	m, _ = m.reduce(tea.KeyPressMsg{Code: tea.KeyTab})
	if got := m.input.Value(); got != "actor:@ada" {
		t.Fatalf("tab left %q, want the completion taken", got)
	}
}
