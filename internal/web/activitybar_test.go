// SPDX-License-Identifier: AGPL-3.0-or-later

package web_test

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"
)

// pillFor is the one pill whose remove control names term.
func pillFor(t *testing.T, page, term string) string {
	t.Helper()
	pills := activeChips(t, page)
	for _, li := range strings.Split(pills, "<li ")[1:] {
		if strings.Contains(li, `aria-label="Remove `+inAttr(term)+`"`) {
			return li
		}
	}
	t.Fatalf("no pill for %s:\n%s", term, pills)
	return ""
}

// A term in force is a pill that says what it selects by and what, with the
// person's picture or the project's colour, a link that flips it between
// is and is not, and a link that drops it and nothing else.
func TestEveryActivityTermIsAPillThatFlipsAndDrops(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	b := f.as("alice")
	b.createTask("infra", "pills")

	expr := "actor:@alice -project:infra kind:task"
	page := b.page("/activity?filter=" + url.QueryEscape(expr))

	actor := pillFor(t, page, "actor:@alice")
	for _, want := range []string{"Person", `class="afpill-op"`, ">is<", `class="avatar"`, ">alice<",
		`href="` + feedHref("-actor:@alice -project:infra kind:task") + `"`,
		`href="` + feedHref("-project:infra kind:task") + `"`} {
		if !strings.Contains(actor, want) {
			t.Errorf("the actor pill lacks %s:\n%s", want, actor)
		}
	}
	project := pillFor(t, page, "-project:infra")
	for _, want := range []string{"Project", ">is not<", `class="afdot`,
		`href="` + feedHref("actor:@alice project:infra kind:task") + `"`,
		`href="` + feedHref("actor:@alice kind:task") + `"`} {
		if !strings.Contains(project, want) {
			t.Errorf("the excluding project pill lacks %s:\n%s", want, project)
		}
	}
	if !strings.Contains(between(t, page, `<ul class="afpills"`, "</ul>"), `<li class="afpill is-negated">`) {
		t.Error("an excluding pill is not drawn apart from an including one")
	}
	if kind := pillFor(t, page, "kind:task"); !strings.Contains(kind, ">Tasks<") {
		t.Errorf("the kind pill does not use the kind's label:\n%s", kind)
	}
}

// The presets are one-click switches over the same expression: Mine is
// actor:me, People only leaves out the system, sync and import channels.
func TestTheActivityPresetsSwitchTheirTerms(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	b := f.as("alice")

	presets := between(t, b.page("/activity"), `<ul class="afpresets"`, "</ul>")
	for _, want := range []string{
		`href="` + feedHref("actor:me") + `" role="switch" aria-checked="false"`,
		`href="` + feedHref("-via:system -via:sync -via:import") + `" role="switch" aria-checked="false"`,
		">Today<", ">This week<",
	} {
		if !strings.Contains(presets, want) {
			t.Errorf("the presets lack %s:\n%s", want, presets)
		}
	}
	on := between(t, b.page("/activity?filter="+url.QueryEscape("kind:task actor:me")), `<ul class="afpresets"`, "</ul>")
	if !strings.Contains(on, `href="`+feedHref("kind:task")+`" role="switch" aria-checked="true"`) {
		t.Errorf("Mine in force is not shown on, or does not turn off:\n%s", on)
	}

	// Another window in force is not Today or This week, and choosing one of
	// them replaces it rather than standing beside it.
	other := between(t, b.page("/activity?filter="+url.QueryEscape("actor:me -kind:session since:30d")), `<ul class="afpresets"`, "</ul>")
	if strings.Count(other, `aria-checked="true"`) != 1 {
		t.Errorf("since:30d turns on more than Mine:\n%s", other)
	}
	if strings.Count(other, "since%3A30d") != 2 || !strings.Contains(other, `session&#43;since%3A2`) {
		t.Errorf("Today or This week does not replace since:30d:\n%s", other)
	}

	page := b.pageFrom("/projects/infra", "/activity")
	if !strings.Contains(between(t, page, `<ul class="afpresets"`, "</ul>"), `href="`+feedHref("project:infra")+`"`) {
		t.Errorf("arriving from a project does not offer that project")
	}
}

// Add filter offers every section, each option adding its term, a chosen one
// taking it out again, and a slashed circle beside each that excludes.
func TestAddFilterOffersEverySectionWithIncludeAndExclude(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	b := f.as("alice")
	b.createTask("infra", "something to filter")

	menu := addFilterMenu(t, b.page("/activity?filter="+url.QueryEscape("kind:task")))
	for _, id := range []string{"person", "project", "kind", "action", "channel", "token"} {
		if !strings.Contains(menu, `<section class="afsec" id="af-`+id+`"`) {
			t.Errorf("Add filter has no %s section", id)
		}
	}
	for _, want := range []string{
		`href="` + feedHref("kind:task actor:me") + `" data-af-term="actor:me"`,
		`data-af-term="project:infra"`,
		`href="` + feedHref("") + `" data-af-term="kind:task" data-af-exclude="` + feedHref("-kind:task") + `" data-af-selected`,
		`data-af-term="action:task.create"`,
		`data-af-term="via:web"`,
		`<a class="afopt-not" href="` + feedHref("kind:task -kind:comment") + `"`,
	} {
		if !strings.Contains(menu, want) {
			t.Errorf("Add filter lacks %s", want)
		}
	}
}

// The time control names the window in force and offers the usual ones; a
// From and To pair is read in the reader's zone and kept in the expression.
func TestTheActivityTimeControlOffersWindows(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	b := f.as("alice")

	page := b.page("/activity?filter=" + url.QueryEscape("kind:task since:7d"))
	button := between(t, page, `popovertarget="af-time"`, "</button>")
	if !strings.Contains(button, "Last 7 days") {
		t.Errorf("the time button does not name the window in force:\n%s", button)
	}
	pop := between(t, page, `<div id="af-time" class="flowmenu aftime" popover>`, `<form`)
	for _, want := range []string{
		`href="` + feedHref("kind:task since:1h") + `"`,
		`href="` + feedHref("kind:task since:7d") + `" aria-current="true"`,
		`href="` + feedHref("kind:task") + `"`,
	} {
		if !strings.Contains(pop, want) {
			t.Errorf("the time control lacks %s:\n%s", want, pop)
		}
	}
	if form := activityTimeForm(t, page); !strings.Contains(form, `name="filter" value="kind:task"`) {
		t.Errorf("the From and To form drops the rest of the filter:\n%s", form)
	}
}

// A filter that cannot be answered keeps the screen: the box holds what was
// typed, the reason is under it with the term at fault marked, and the
// pill for that term is marked too.
func TestARefusedActivityFilterMarksTheBadTerm(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	b := f.as("alice")

	for _, tc := range []struct {
		expr, bad string
		status    int
	}{
		{"actor:me kind:spaceship", "kind:spaceship", http.StatusBadRequest},
		{"project:nowhere kind:task", "project:nowhere", http.StatusNotFound},
	} {
		resp := b.get("/activity?filter=" + url.QueryEscape(tc.expr))
		page := body(t, resp)
		if resp.StatusCode != tc.status {
			t.Errorf("%s answered %d, want a refusal", tc.expr, resp.StatusCode)
		}
		errBox := between(t, page, `<div class="actbar-error" id="activity-filter-error" role="alert">`, "</div>")
		if !strings.Contains(errBox, "<mark>"+tc.bad+"</mark>") {
			t.Errorf("%s: the refusal does not mark %s:\n%s", tc.expr, tc.bad, errBox)
		}
		if !strings.Contains(activityFilterForm(t, page), `aria-invalid="true" aria-describedby="activity-filter-error"`) {
			t.Errorf("%s: the box is not tied to the refusal", tc.expr)
		}
		if !strings.Contains(between(t, page, `<ul class="afpills"`, "</ul>"), `<li class="afpill is-bad">`) {
			t.Errorf("%s: the pill at fault is not marked", tc.expr)
		}
	}
}

// An empty result offers to drop the narrowest term rather than only to
// start again.
func TestAnEmptyActivityResultOffersTheNarrowestTerm(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	b := f.as("alice")
	b.createTask("infra", "not a comment")

	rows := activityRows(t, b.page("/activity?filter="+url.QueryEscape("kind:task action:comment.add")))
	if !strings.Contains(rows, `<a href="`+feedHref("kind:task")+`">Try without action:comment.add</a>`) {
		t.Errorf("the empty state does not offer to drop the action:\n%s", rows)
	}
}

// A row's actor, project, kind and channel each narrow the feed, and carry
// their term so a modifier click can exclude it instead; rows sit under a
// heading for their day.
func TestAnActivityRowNarrowsByEachOfItsFacts(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	b := f.as("alice")
	b.createTask("infra", "a row with facts")

	rows := activityRows(t, b.page("/activity"))
	for _, want := range []string{
		`<li class="actday" data-day="`,
		`class="actrow-proj" href="` + feedHref("project:infra") + `" data-af-term="project:infra"`,
		`class="actrow-kind" href="` + feedHref("kind:task") + `" data-af-term="kind:task"`,
		`class="via-link" href="` + feedHref("via:web") + `" data-af-term="via:web"`,
		`data-af-actor="actor:@alice"`,
	} {
		if !strings.Contains(rows, want) {
			t.Errorf("the rows lack %s:\n%s", want, rows)
		}
	}
}

// Back-to-back work by one actor on one task folds into one row that says
// what it did and counts it, the entries a toggle away, each with its own
// Raw; a row whose sentence says the verb carries no badge.
func TestARunOfActivityFoldsIntoOneCountedRow(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	b := f.as("alice")
	ref := b.createTask("infra", "worked through")
	for v := 1; v <= 3; v++ {
		resp := b.post("/tasks/"+ref, url.Values{"title": {"worked through " + strconv.Itoa(v)}, "version": {strconv.Itoa(v)}})
		_ = resp.Body.Close()
		wantStatus(t, resp, http.StatusSeeOther)
	}
	b.createTask("infra", "on its own")

	rows := activityRows(t, b.page("/activity"))
	if n := strings.Count(rows, `class="actrow is-run`); n != 1 {
		t.Fatalf("%d folded rows, want 1:\n%s", n, rows)
	}
	run := between(t, rows, `class="actrow is-run`, "</details>")
	for _, want := range []string{
		`>` + strings.ToUpper(ref) + `</a> and updated it 3 times</span>`,
		`<details class="actrun"><summary>4 entries</summary>`,
	} {
		if !strings.Contains(run, want) {
			t.Errorf("the folded row lacks %s:\n%s", want, run)
		}
	}
	if n := strings.Count(run, `<span class="actrow-tools"><a class="btn link small rawopen"`); n != 4 {
		t.Errorf("the folded row's entries carry %d Raw controls, want 4:\n%s", n, run)
	}
	if n := strings.Count(rows, `class="actrow-tools"`); n != 5 {
		t.Errorf("the feed carries %d Raw controls, want one per entry, 5", n)
	}
	if strings.Contains(rows, `class="badge`) {
		t.Errorf("a row whose sentence says its verb still carries a badge:\n%s", rows)
	}
}

// The task, project and actor screens lead to the feed narrowed to them.
func TestTheTaskProjectAndActorScreensLeadToTheirActivity(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	b := f.as("alice")
	ref := b.createTask("infra", "leads to its activity")

	history := between(t, b.page("/tasks/"+ref), `<h2>History</h2>`, "</div>")
	if !strings.Contains(history, `href="`+feedHref("task:"+strings.ToUpper(ref))+`"`) {
		t.Errorf("the task's history does not lead to its activity:\n%s", history)
	}
	tools := between(t, b.page("/projects/infra"), `<div class="meta projhead-meta pagehead-sub">`, "</div>\n  </div>")
	if !strings.Contains(tools, `<a class="projhead-fields projhead-activity" href="`+feedHref("project:infra")+`">`) {
		t.Errorf("the project page does not lead to its activity:\n%s", tools)
	}
	heading := between(t, b.page("/projects/infra"), `<div class="headtip"><h1>`, "</div>")
	if !strings.Contains(heading, `<a class="projhead-acticon" href="`+feedHref("project:infra")+`" title="Activity" aria-label="Activity">`) {
		t.Errorf("the project's heading does not lead to its activity on a phone:\n%s", heading)
	}
	sheet := body(t, b.get("/assets/app.css"))
	var phoneLink, phoneIcon, wideIcon bool
	for _, r := range cssRules(sheet) {
		switch {
		case r.selector == ".projhead-activity" && strings.Contains(r.media, "max-width: 599px"):
			phoneLink = strings.Contains(r.body, "display: none")
		case r.selector == ".projhead-acticon" && strings.Contains(r.media, "max-width: 599px"):
			phoneIcon = strings.Contains(r.body, "display: inline-flex")
		case r.selector == ".projhead-acticon" && strings.Contains(r.media, "min-width: 600px"):
			wideIcon = strings.Contains(r.body, "display: none")
		}
	}
	if !phoneLink || !phoneIcon || !wideIcon {
		t.Errorf("a phone hides the line's link (%v) and shows the icon (%v), a wider screen hides the icon (%v); want all three",
			phoneLink, phoneIcon, wideIcon)
	}
	recent := between(t, b.page("/actors/alice"), `<div class="sechead"><h2 id="actor-recent">`, "</div>")
	if !strings.Contains(recent, `href="`+feedHref("actor:@alice")+`"`) {
		t.Errorf("the actor screen does not lead to their activity:\n%s", recent)
	}
}
