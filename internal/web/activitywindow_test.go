// SPDX-License-Identifier: AGPL-3.0-or-later

package web_test

import (
	"html"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

// activityFilterForm is the feed's expression box form, and only it.
func activityFilterForm(t *testing.T, page string) string {
	t.Helper()
	form := between(t, page, `<form method="get" action="/activity" class="actbar-form" role="search">`, "</form>")
	if form == "" {
		t.Fatalf("the feed has no filter form:\n%s", page)
	}
	return form
}

// activityTimeForm is the time control's From and To form, and only it.
func activityTimeForm(t *testing.T, page string) string {
	t.Helper()
	form := between(t, page, `<form method="get" action="/activity" class="aftime-form">`, "</form>")
	if form == "" {
		t.Fatalf("the feed has no time form:\n%s", page)
	}
	return form
}

// addFilterMenu is the Add filter popover, and only it.
func addFilterMenu(t *testing.T, page string) string {
	t.Helper()
	menu := between(t, page, `<div id="af-add" class="flowmenu afmenu" popover data-af-menu>`, `<p class="afmenu-empty`)
	if menu == "" {
		t.Fatalf("the feed has no Add filter menu:\n%s", page)
	}
	return menu
}

// inAttr is a value as an attribute of the page writes it.
func inAttr(v string) string { return strings.ReplaceAll(html.EscapeString(v), "+", "&#43;") }

// feedHref is the feed narrowed to an expression, as an attribute of the
// page writes it.
func feedHref(expr string) string {
	if expr == "" {
		return "/activity"
	}
	return inAttr("/activity?" + url.Values{"filter": {expr}}.Encode())
}

// activityRows is the feed's row list, and only it.
func activityRows(t *testing.T, page string) string {
	t.Helper()
	rows := between(t, page, `id="live-feed"`, `<div class="rawslot">`)
	if rows == "" {
		t.Fatalf("the feed has no row list:\n%s", page)
	}
	return rows
}

// listed reports whether a feed's rows name a task.
func listed(rows, ref string) bool { return strings.Contains(rows, `href="/tasks/`+ref+`"`) }

// The audit log could be narrowed by everything but when and what was done,
// which the app's audit screen and `tix admin audit` both offer. The bounds
// are read in the reader's own zone, which here is nine hours off the clock's.
func TestTheActivityFeedNarrowsToATimeWindow(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	b := f.as("alice")
	zone, err := time.LoadLocation("Asia/Tokyo")
	if err != nil {
		t.Fatalf("loading the reader's zone: %v", err)
	}
	set := b.post("/timezone", url.Values{"timezone": {"Asia/Tokyo"}, "next": {"/settings"}})
	_ = set.Body.Close()
	start := f.clock.Now().In(zone)
	early := b.createTask("infra", "made in the morning")
	f.clock.Advance(3 * time.Hour)
	late := b.createTask("infra", "made in the afternoon")

	at := func(d time.Duration) string { return start.Add(d).Format("2006-01-02T15:04") }
	for _, tc := range []struct {
		name, query   string
		kept, dropped string
	}{
		{"from", "from=" + at(time.Hour), late, early},
		{"to", "to=" + at(time.Hour), early, late},
		{"to is inclusive of its minute", "to=" + at(3*time.Hour), late, ""},
		{"a bare date keeps the whole day", "to=" + start.Format("2006-01-02"), late, ""},
		{"both", "from=" + at(-time.Hour) + "&to=" + at(time.Hour), early, late},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rows := activityRows(t, b.page("/activity?"+tc.query))
			if !listed(rows, tc.kept) {
				t.Errorf("%s dropped %s, which is inside the window:\n%s", tc.query, tc.kept, rows)
			}
			if tc.dropped != "" && listed(rows, tc.dropped) {
				t.Errorf("%s kept %s, which is outside the window:\n%s", tc.query, tc.dropped, rows)
			}
		})
	}
}

// What was done is the action an entry records, matched exactly, the way
// `tix admin audit --action` matches it.
func TestTheActivityFeedNarrowsToAnAction(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	b := f.as("alice")
	ref := b.createTask("infra", "created, never commented")

	created := activityRows(t, b.page("/activity?action=task.create"))
	if !listed(created, ref) {
		t.Errorf("the task.create action dropped a created task:\n%s", created)
	}
	other := activityRows(t, b.page("/activity?action=comment.create"))
	if listed(other, ref) {
		t.Errorf("the comment.create action kept a task that was only created:\n%s", other)
	}
	if !strings.Contains(addFilterMenu(t, b.page("/activity")), `data-af-term="action:task.create"`) {
		t.Error("Add filter does not offer the task.create action")
	}
}

// The old From, To and action parameters still open the window they name. The
// screen folds them into the expression, From and To read in the reader's
// zone, and from then on they are terms like any other: a pill each that
// clears only it, the time form holding the window, and part of every link,
// so paging and a live refresh keep it.
func TestTheActivityWindowAndActionAreShownAndKept(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	b := f.as("alice")
	set := b.post("/timezone", url.Values{"timezone": {"Asia/Tokyo"}, "next": {"/settings"}})
	_ = set.Body.Close()
	b.createTask("infra", "inside the window")

	page := b.page("/activity?action=task.create&from=2025-12-31&to=2026-01-02T10:30")
	terms := []string{"action:task.create", "since:2025-12-31T00:00:00+09:00", "until:2026-01-02T10:30:59.999999999+09:00"}
	expr := strings.Join(terms, " ")

	if form := activityFilterForm(t, page); !strings.Contains(form, `name="filter" value="`+inAttr(expr)+`"`) {
		t.Errorf("the box does not hold the folded expression %q:\n%s", expr, form)
	}
	if !strings.Contains(page, `data-af-canonical="`+feedHref(expr)+`"`) {
		t.Errorf("the screen does not name the address it means")
	}
	times := activityTimeForm(t, page)
	for _, want := range []string{
		`type="datetime-local" name="from" value="2025-12-31T00:00"`,
		`type="datetime-local" name="to" value="2026-01-02T10:30"`,
		`name="filter" value="action:task.create"`,
	} {
		if !strings.Contains(times, want) {
			t.Errorf("the time form does not hold %s:\n%s", want, times)
		}
	}

	pills := activeChips(t, page)
	for i, term := range terms {
		rest := append(append([]string{}, terms[:i]...), terms[i+1:]...)
		if !strings.Contains(pills, `aria-label="Remove `+inAttr(term)+`"`) {
			t.Errorf("the %s term has no pill:\n%s", term, pills)
		}
		if !strings.Contains(pills, `href="`+feedHref(strings.Join(rest, " "))+`"`) {
			t.Errorf("the %s pill does not clear only its own term:\n%s", term, pills)
		}
	}
	if !strings.Contains(pills, "Task create") {
		t.Errorf("the action pill does not name the action:\n%s", pills)
	}
	feed := html.UnescapeString(between(t, page, `data-feed="`, `"`))
	if want := "/activity/feed?" + (url.Values{"filter": {expr}}).Encode(); feed != want {
		t.Errorf("the live refresh does not carry the whole filter: %s", feed)
	}
}

// A bound that is not a date is refused rather than quietly ignored, which
// would show the whole log under a filter the reader thinks is applied.
func TestAnUnreadableActivityWindowIsRefused(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	b := f.as("alice")
	for _, query := range []string{"from=yesterday", "to=2026-13-01", "from=2026-01-02&to=2026-01-01"} {
		resp := b.get("/activity?" + query)
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("%s answered %d, not a refusal", query, resp.StatusCode)
		}
	}
}

// The whole expression travels in filter=, so a link built by the CLI or
// another client opens the same rows here, and the form and its chip keep it.
func TestTheActivityFeedTakesTheWholeExpression(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	b := f.as("alice")
	ref := b.createTask("infra", "filtered by expression")

	kept := activityRows(t, b.page("/activity?filter="+url.QueryEscape("project:infra action:task.*")))
	if !listed(kept, ref) {
		t.Errorf("project:infra action:task.* dropped a task created in infra:\n%s", kept)
	}
	dropped := activityRows(t, b.page("/activity?filter="+url.QueryEscape("-action:task.*")))
	if listed(dropped, ref) {
		t.Errorf("-action:task.* kept a task that was only created:\n%s", dropped)
	}

	page := b.page("/activity?filter=" + url.QueryEscape("-kind:comment") + "&action=task.create")
	if form := activityFilterForm(t, page); !strings.Contains(form, `name="filter" value="-kind:comment action:task.create"`) {
		t.Errorf("the filter form drops the expression:\n%s", form)
	}
	chips := activeChips(t, page)
	if !strings.Contains(chips, `<li class="afpill is-negated">`) || !strings.Contains(chips, `href="`+feedHref("action:task.create")+`"`) {
		t.Errorf("the expression's negated term has no pill that clears only it:\n%s", chips)
	}
	if !strings.Contains(chips, `href="`+feedHref("kind:comment action:task.create")+`"`) {
		t.Errorf("the negated pill does not offer to include instead:\n%s", chips)
	}

	resp := b.get("/activity?filter=" + url.QueryEscape("kind:spaceship"))
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("an unknown kind answered %d, not a refusal", resp.StatusCode)
	}
}
