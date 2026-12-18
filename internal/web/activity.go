// SPDX-License-Identifier: AGPL-3.0-or-later

package web

import (
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/heliopsy/tix/internal/activity"
	"github.com/heliopsy/tix/internal/core"
)

// activityRoutes are the tenant-wide activity feed and the fragment its live
// update reloads.
func (h *handler) activityRoutes() []route {
	services := []string{
		"ListAudit", "AuditFacets", "GetActor", "GetTask", "ListProjects", "ListWorkflows", "GetTenant", "ListUsers",
	}
	return []route{
		get(RouteActivity, "activity.html", h.showActivity, services...),
		// The feed fragment renders through the same template set as the full
		// screen -- see showActivityFeed -- so it is bound to the same
		// template file here, even though the handler executes only one of
		// its named blocks rather than the whole page.
		get(RouteActivityFeed, "activity.html", h.showActivityFeed, services...),
	}
}

// activityGroup is one row the tenant-wide feed renders: a history group
// (history.go) plus the human name of the record it happened to, where it
// links, and the list it belongs to -- none of which the task-scoped history
// view needs, since its whole page is already about one task in one list.
// Accent is the zero value when the entry names no task, or names one whose
// project could not be resolved, and the row then carries no project marking
// at all rather than an empty badge.
//
// ActorHref is where the row's actor name links: the same feed filtered to
// that actor. An actor is the one thing every row has, and following one was
// the question this screen could not answer at all.
type activityGroup struct {
	Group       historyGroup
	Subject     string
	SubjectHref string
	ActorHref   string
	ViaHref     string
	Accent      projectAccent
}

// activityQuery is the filter the feed is showing, read from the URL so the
// address bar addresses the screen's state and a filtered feed can be
// bookmarked, shared and reloaded.
type activityQuery struct {
	// Filter is an activity filter expression, the language `tix audit ls
	// --filter` and the API's filter parameter take.
	Filter string
	Text   string
	Actor  string
	Kind   string
	Source string
	Via    string
	Token  string
	Action string
	// From and To bound the feed in time, as the reader typed them: a
	// datetime-local value or a bare date, both read in the reader's zone.
	From string
	To   string
}

// activityQueryFrom reads the filter out of a request's query string.
func activityQueryFrom(r *http.Request) activityQuery {
	q := r.URL.Query()
	return activityQuery{
		Filter: strings.TrimSpace(q.Get("filter")),
		Text:   strings.TrimSpace(q.Get("q")),
		Actor:  strings.TrimSpace(q.Get("actor")),
		Kind:   strings.TrimSpace(q.Get("kind")),
		Source: strings.TrimSpace(q.Get("source")),
		Via:    strings.TrimSpace(q.Get("via")),
		Token:  strings.TrimSpace(q.Get("token")),
		Action: strings.TrimSpace(q.Get("action")),
		From:   strings.TrimSpace(q.Get("from")),
		To:     strings.TrimSpace(q.Get("to")),
	}
}

// Active reports whether anything is being filtered out.
func (q activityQuery) Active() bool {
	return q.Filter != "" || q.Text != "" || q.Actor != "" || q.Kind != "" || q.Source != "" || q.Via != "" || q.Token != "" ||
		q.Action != "" || q.From != "" || q.To != ""
}

// values renders the filter as query parameters, dropping the empty ones so a
// shared link carries only what was actually chosen.
func (q activityQuery) values() url.Values {
	out := url.Values{}
	for name, value := range map[string]string{
		"filter": q.Filter, "q": q.Text, "actor": q.Actor, "kind": q.Kind, "source": q.Source,
		"via": q.Via, "token": q.Token, "action": q.Action, "from": q.From, "to": q.To,
	} {
		if value != "" {
			out.Set(name, value)
		}
	}
	return out
}

// Href is this filter as a link to the feed, optionally moved to a cursor.
func (q activityQuery) Href(cursor string) string {
	values := q.values()
	if cursor != "" {
		values.Set("cursor", cursor)
	}
	if len(values) == 0 {
		return RouteActivity
	}
	return RouteActivity + "?" + values.Encode()
}

// FeedHref is this filter as a link to the row-list fragment a live page
// re-fetches, so an update re-renders the feed the reader narrowed rather
// than widening it back out to everything.
func (q activityQuery) FeedHref() string {
	values := q.values()
	if len(values) == 0 {
		return RouteActivityFeed
	}
	return RouteActivityFeed + "?" + values.Encode()
}

// WithActor is this filter narrowed to one actor, which is what a row's actor
// name links to.
func (q activityQuery) WithActor(id string) string {
	q.Actor = id
	return q.Href("")
}

// WithVia is this filter narrowed to one channel, and to the token when the
// entry names one, which is what a row's channel links to.
func (q activityQuery) WithVia(v core.Via) string {
	v = v.Known()
	q.Via, q.Token = string(v.Kind), v.TokenName
	return q.Href("")
}

// activityTimeLayouts are the forms a From or To value may take: what a
// datetime-local input posts, and a bare date for a typed address.
var activityTimeLayouts = []string{SnoozeAtLayout, time.DateOnly}

// window reads From and To as instants in loc. To is inclusive: a minute or
// a day names everything up to its own end, so "to 2026-11-12" keeps that
// whole day.
func (q activityQuery) window(loc *time.Location) (since, until *time.Time, err error) {
	if q.From != "" {
		start, _, ok := activityInstant(q.From, loc)
		if !ok {
			return nil, nil, core.Invalid("from %q is not a date and time", q.From)
		}
		since = &start
	}
	if q.To != "" {
		start, span, ok := activityInstant(q.To, loc)
		if !ok {
			return nil, nil, core.Invalid("to %q is not a date and time", q.To)
		}
		end := start.Add(span - time.Nanosecond)
		until = &end
	}
	if since != nil && until != nil && until.Before(*since) {
		return nil, nil, core.Invalid("the time window ends before it starts")
	}
	return since, until, nil
}

// activityInstant parses one window bound and reports how long a stretch
// it names: a minute for a date and time, a day for a date.
func activityInstant(value string, loc *time.Location) (time.Time, time.Duration, bool) {
	for _, layout := range activityTimeLayouts {
		if t, err := time.ParseInLocation(layout, value, loc); err == nil {
			if layout == time.DateOnly {
				return t, t.AddDate(0, 0, 1).Sub(t), true
			}
			return t, time.Minute, true
		}
	}
	return time.Time{}, 0, false
}

// WindowLabel is a window bound's chip text: the value with the date and
// the time apart.
func (activityQuery) WindowLabel(value string) string {
	return strings.Replace(value, "T", " ", 1)
}

// FromInput and ToInput are the window bounds as a datetime-local input
// holds them, so a bare date from a typed address survives the next submit
// of the form: a From day starts at 00:00 and a To day ends at 23:59.
func (q activityQuery) FromInput() string { return windowInput(q.From, "T00:00") }

// ToInput is the To bound as a datetime-local input holds it.
func (q activityQuery) ToInput() string { return windowInput(q.To, "T23:59") }

// windowInput adds clock to a bare date and leaves anything else alone.
func windowInput(value, clock string) string {
	if _, err := time.Parse(time.DateOnly, value); err == nil {
		return value + clock
	}
	return value
}

// ViaLabel is the channel filter's chip text.
func (q activityQuery) ViaLabel() string {
	if l, ok := viaChoiceLabels[core.ViaKind(q.Via)]; ok {
		return l
	}
	return q.Via
}

// Without is this filter with one field cleared, which is what each active
// filter's own remove control links to.
func (q activityQuery) Without(name string) string {
	switch name {
	case "filter":
		q.Filter = ""
	case "q":
		q.Text = ""
	case "actor":
		q.Actor = ""
	case "kind":
		q.Kind = ""
	case "source":
		q.Source = ""
	case "via":
		q.Via = ""
	case "token":
		q.Token = ""
	case "action":
		q.Action = ""
	case "from":
		q.From = ""
	case "to":
		q.To = ""
	}
	return q.Href("")
}

// activityView is what the activity screen, and its live-update fragment,
// render. Both are built by buildActivityView, so a row that arrives live is
// produced by the exact same grouping and wording as one that was already on
// the page at load.
type activityView struct {
	Groups     []activityGroup
	Names      actorNames
	Cursor     string
	Pager      pager
	Query      activityQuery
	ActorLabel string
	Kinds      []activityChoice
	Sources    []core.Source
	Vias       []viaChoice
	TokenNames []string
	Actions    []string
	// Raw is the raw entry dialog the address asks for, drawn open.
	Raw *rawEntry
}

// RawOpener is the Raw control of one row, a link to this page of the feed
// with the row's dialog open.
func (v activityView) RawOpener(g activityGroup) rawOpener {
	return newRawOpener(v.Query.Href(v.Cursor), "", g.Group, false)
}

// attachRaw draws the raw entry dialog the request names, when it names a
// row on this page.
func (v *activityView) attachRaw(open string) {
	seq, ok := rawGroupID(open, "")
	if !ok {
		return
	}
	for _, g := range v.Groups {
		if g.Group.Latest().Entry.Seq == seq {
			v.Raw = newRawEntry(open, v.Query.Href(v.Cursor), g.Group, v.Names, g.Subject, g.SubjectHref)
			return
		}
	}
}

// activityChoice is one option of the subject-kind control: the value the
// filter carries and the words the control shows for it.
type activityChoice struct {
	Value string
	Label string
}

// activityKinds are the subject kinds the filter offers, in the order they
// read: every subject type the service records, from core's one list. The
// list is fixed rather than derived from the page on screen, so the control
// does not change shape as a reader pages through.
var activityKinds = kindChoices()

// kindChoices turns core's subject kinds into the control's options.
func kindChoices() []activityChoice {
	kinds := core.AuditKinds()
	out := make([]activityChoice, len(kinds))
	for i, k := range kinds {
		out[i] = activityChoice{Value: k.Type, Label: k.Label}
	}
	return out
}

// activitySources are the surfaces a change can arrive from.
var activitySources = core.AuditSources

// showActivity renders recent tenant activity, newest first.
func (h *handler) showActivity(w http.ResponseWriter, r *http.Request) error {
	query := activityQueryFrom(r)
	pos, err := locate(r, activityPageSize, func(cursor string, limit int) (int, string, error) {
		entries, next, err := h.scanAudit(r, query, cursor, limit)
		return len(entries), next, err
	})
	if err != nil {
		return err
	}
	data, err := h.buildActivityView(r, pos.Cursor)
	if err != nil {
		return err
	}
	data.Pager = data.Pager.counted(pos, activityPageSize)
	data.attachRaw(dialogOf(r).Open)
	return h.render(w, r, "activity.html", "Activity", data)
}

// showActivityFeed renders only the row list, newest first, with no cursor:
// the fragment a page with live.js loaded fetches after its WebSocket
// connection says something changed. It shares buildActivityView with the
// full screen and executes the very block that screen uses for its rows, so
// there is exactly one implementation of what a row looks like, on load and
// live alike. It reads the same filter from its own query string, which the
// page passes along, so a live update never widens a feed the reader
// narrowed.
func (h *handler) showActivityFeed(w http.ResponseWriter, r *http.Request) error {
	data, err := h.buildActivityView(r, "")
	if err != nil {
		return err
	}
	v := h.newView(r, "activity.html", "Activity", data)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	return h.templatesFor(r)["activity.html"].ExecuteTemplate(w, "activity-rows", v)
}

// activityPageSize is how many audit entries one screen of the feed shows.
const activityPageSize = 50

// buildActivityView loads a page of tenant audit entries and folds them into
// the same grouped, sentence-rendered rows history.go builds for one task's
// history, generalised across every subject the entries name. See
// groupHistory and continuesChain for the grouping rule, which is otherwise
// unchanged: the only addition continuesChain needed is that two hops must
// share a subject before they may chain, since a tenant-wide stream, unlike
// one task's own trail, interleaves many subjects.
//
// The project every row carries is resolved from one ListProjects call for
// the whole page, not one lookup per row: a mixed feed can have dozens of
// rows naming a handful of lists, and this is the same map, built the same
// way, that tasks.go hands the task list for its own accent stripes.
func (h *handler) buildActivityView(r *http.Request, cursor string) (activityView, error) {
	query := activityQueryFrom(r)
	data, err := h.buildActivityViewFor(r, query, cursor, activityPageSize)
	if err != nil {
		return activityView{}, err
	}
	data.TokenNames, data.Actions = h.activitySuggestions(r, data.TokenNames, data.Actions, query)
	return data, nil
}

// buildActivityViewFor is buildActivityView over a filter and a page size the
// caller chose, which is how the actor screen draws one actor's latest entries
// with the feed's own grouping and wording.
func (h *handler) buildActivityViewFor(r *http.Request, query activityQuery, cursor string, limit int) (activityView, error) {
	entries, next, err := h.scanAudit(r, query, cursor, limit)
	if err != nil {
		return activityView{}, err
	}
	projects, _, err := h.allProjects(r, true)
	if err != nil {
		return activityView{}, err
	}
	accents := projectAccents(projects)

	// entries arrive newest first; chaining reads left to right in time, so
	// it runs oldest first and the result is reversed back to newest first,
	// exactly as attachHistory does for one task's own trail.
	rows := make([]historyRow, len(entries))
	for i, entry := range entries {
		rows[len(entries)-1-i] = historyRow{Entry: entry, Changed: changedFields(entry)}
	}
	groups := groupHistory(rows)

	page := activity.NewPage(r.Context(), h.svc, projects, entries, query.Actor)
	names := actorNamesFrom(page, h.actorHandles(r))
	data := activityView{
		Groups: make([]activityGroup, len(groups)), Cursor: cursor,
		Pager: newPager(r, RouteActivity, next, len(groups), "entries",
			"filter", "q", "kind", "actor", "source", "via", "token", "action", "from", "to"),
		Names: names, Query: query, Kinds: activityKinds, Sources: activitySources,
		Vias: viaChoices(), TokenNames: tokenNames(entries, query.Token),
		Actions: actionNames(entries, query.Action),
	}
	if query.Actor != "" {
		data.ActorLabel = names.Label(query.Actor)
	}
	for i, g := range groups {
		entry := g.Latest().Entry
		subject := page.Subject(entry)
		data.Groups[len(groups)-1-i] = activityGroup{
			Group: g, Subject: subject.Label, SubjectHref: subject.Link,
			ActorHref: query.WithActor(entry.ActorID), ViaHref: query.WithVia(entry.Via),
			Accent: accents[subject.ProjectID],
		}
	}
	return data, nil
}

// scanAudit reads one page of audit entries and reports the cursor to resume
// from.
//
// Every part of the filter, the free-text box included, is handed to the
// store. It used to apply the box here, over entries the store had already
// returned, looping across store pages until it had a screenful; the cursor
// it carried forward then named the end of the last store page it read rather
// than the last entry it showed, so every match beyond the screenful was
// skipped by Next instead of waiting there. A page the store answers whole is
// a page whose cursor is the store's own.
func (h *handler) scanAudit(r *http.Request, query activityQuery, cursor string, limit int) ([]core.AuditEntry, string, error) {
	since, until, err := query.window(h.readerZone(r))
	if err != nil {
		return nil, "", err
	}
	filter := core.AuditFilter{Expr: query.Filter, Text: query.Text, Since: since, Until: until, Page: core.Page{
		Cursor: cursor, Sort: "seq", Direction: core.Descending, Limit: limit,
	}}
	if query.Actor != "" {
		filter.ActorIDs = []string{query.Actor}
	}
	if query.Kind != "" {
		filter.SubjectType = query.Kind
	}
	if query.Source != "" {
		filter.Sources = []core.Source{core.Source(query.Source)}
	}
	if query.Via != "" {
		filter.Vias = []core.ViaKind{core.ViaKind(query.Via)}
	}
	if query.Token != "" {
		filter.Tokens = []string{query.Token}
	}
	if query.Action != "" {
		filter.Actions = []string{query.Action}
	}
	entries, next, err := h.svc.ListAudit(r.Context(), filter)
	if err != nil {
		return nil, "", err
	}
	return entries, next, nil
}

// userLabel is what a user record is called on a screen: the name they
// gave, or their email when they gave none, never the account id.
func userLabel(u core.User) string {
	if u.DisplayName != "" {
		return u.DisplayName
	}
	return u.Email
}

// actorNamesFrom labels the actors a page of entries already looked up, so
// the rows and their sentences need no lookup of their own.
func actorNamesFrom(page *activity.Page, directory func() []string) actorNames {
	actors := page.Actors()
	out := actorNames{labels: make(map[string]string, len(actors)), pictures: make(map[string]string, len(actors)),
		directory: directory}
	for id, a := range actors {
		out.labels[id] = a.Handle
		out.pictures[id] = a.AvatarImage
	}
	return out
}

// activitySuggestions are what the token and action boxes offer: the token
// names the reader's whole visible log holds and every action recorded
// against the chosen kind, or against any kind. When the facets cannot be
// read the suggestions drawn from the page stand.
func (h *handler) activitySuggestions(r *http.Request, tokens, actions []string, query activityQuery) ([]string, []string) {
	facets, err := h.svc.AuditFacets(r.Context())
	if err != nil || facets == nil {
		return tokens, actions
	}
	var known []string
	for _, k := range facets.Kinds {
		if query.Kind == "" || query.Kind == k.Type {
			known = append(known, k.Actions...)
		}
	}
	return suggestions(query.Token, facets.Tokens), suggestions(query.Action, known)
}

// tokenNames are the token names the token box suggests: the ones on this page
// and the one being filtered by, sorted, each once.
func tokenNames(entries []core.AuditEntry, current string) []string {
	return suggestions(current, tokenNamesOf(entries))
}

// actionNames are the actions the action box suggests, the same way.
func actionNames(entries []core.AuditEntry, current string) []string {
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.Action)
	}
	return suggestions(current, names)
}

// suggestions is current and names, sorted, each once, the empty left out.
func suggestions(current string, names []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, name := range append([]string{current}, names...) {
		if name != "" && !seen[name] {
			seen[name] = true
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return out
}

// tokenNamesOf lists the token name of every entry that has one.
func tokenNamesOf(entries []core.AuditEntry) []string {
	out := make([]string, 0, len(entries))
	for _, e := range entries {
		out = append(out, e.Via.TokenName)
	}
	return out
}
