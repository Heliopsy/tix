// SPDX-License-Identifier: AGPL-3.0-or-later

package web_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// waitingOnOpenWork leaves a task in doing that depends on one still in todo,
// and answers both references.
func waitingOnOpenWork(t *testing.T, b *browser) (waiter, open string) {
	t.Helper()
	open = b.createTask("infra", "still open")
	waiter = b.createTask("infra", "waiter")
	resp := b.post("/tasks/"+waiter+"/deps", url.Values{"depends_on": {open}})
	_ = resp.Body.Close()
	wantStatus(t, resp, http.StatusSeeOther)
	moved := b.post("/tasks/"+waiter+"/transition", url.Values{"to": {"doing"}})
	_ = moved.Body.Close()
	wantStatus(t, moved, http.StatusSeeOther)
	return waiter, open
}

// toastAfter follows a mutation's redirect and answers the toast it lands on.
func toastAfter(t *testing.T, b *browser, resp *http.Response) string {
	t.Helper()
	_ = resp.Body.Close()
	wantStatus(t, resp, http.StatusSeeOther)
	return between(t, b.page(resp.Header.Get("Location")), `class="flash"`, "</p>")
}

func TestMovingToDoneFromTheTaskScreenNamesOpenDependencies(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	b := f.as("alice")
	waiter, open := waitingOnOpenWork(t, b)

	toast := toastAfter(t, b, b.post("/tasks/"+waiter+"/transition", url.Values{"to": {"done"}}))
	want := strings.ToUpper(waiter) + " is done but still waits on " + strings.ToUpper(open) + " (todo)"
	if !strings.Contains(toast, want) {
		t.Errorf("toast = %q, want it to hold %q", toast, want)
	}
}

func TestMovingToDoneOnTheBoardNamesOpenDependencies(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	b := f.as("alice")
	waiter, open := waitingOnOpenWork(t, b)

	toast := toastAfter(t, b, b.post("/projects/infra/move", url.Values{"ref": {waiter}, "to": {"done"}}))
	if !strings.Contains(toast, "still waits on "+strings.ToUpper(open)+" (todo)") {
		t.Errorf("toast = %q, want it to name %s", toast, open)
	}
}

func TestTickingATaskDoneNamesOpenDependencies(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	b := f.as("alice")
	waiter, open := waitingOnOpenWork(t, b)

	toast := toastAfter(t, b, b.post("/tasks/"+waiter+"/complete", url.Values{"next": {"/tasks"}}))
	if !strings.Contains(toast, "still waits on "+strings.ToUpper(open)+" (todo)") {
		t.Errorf("toast = %q, want it to name %s", toast, open)
	}
}

func TestBulkMovingToDoneNamesOpenDependencies(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	b := f.as("alice")
	waiter, open := waitingOnOpenWork(t, b)

	toast := toastAfter(t, b, b.post("/tasks/bulk", url.Values{
		"action": {"move"}, "to": {"done"}, "ref": {waiter}, "next": {"/tasks"},
	}))
	if !strings.Contains(toast, "still waits on "+strings.ToUpper(open)+" (todo)") {
		t.Errorf("toast = %q, want it to name %s", toast, open)
	}
}

func TestTheOpenDependencyNoticeIsTranslated(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	b := f.as("alice")
	waiter, open := waitingOnOpenWork(t, b)
	b.setCookie("tix_lang", "bg")

	toast := toastAfter(t, b, b.post("/tasks/"+waiter+"/transition", url.Values{"to": {"done"}}))
	want := strings.ToUpper(waiter) + " е done, но все още чака " + strings.ToUpper(open) + " (todo)"
	if !strings.Contains(toast, want) {
		t.Errorf("toast = %q, want it to hold %q", toast, want)
	}
}

func TestCancellingATaskWithOpenDependenciesSaysNothingOfThem(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	b := f.as("alice")
	waiter, _ := waitingOnOpenWork(t, b)

	toast := toastAfter(t, b, b.post("/tasks/"+waiter+"/transition", url.Values{"to": {"cancelled"}}))
	if strings.Contains(toast, "still waits") {
		t.Errorf("a cancelled move warned: %q", toast)
	}
}
