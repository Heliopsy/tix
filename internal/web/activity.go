// SPDX-License-Identifier: AGPL-3.0-or-later

package web

import (
	"html/template"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/heliopsy/tix/internal/activity"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/query"
)

// queryParseActivity and queryQuote are the grammar's own parser and quoting,
// named here because the handlers' parameter is called query.
var (
	queryParseActivity = query.ParseActivity
	queryQuote         = query.Quote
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
// links, the list it belongs to, and the links that narrow the feed to its
// actor, project, kind and channel. Accent is the zero value when the entry
// names no task, or names one whose project could not be resolved, and the
// row then carries no project marking at all rather than an empty badge.
//
// Each narrowing link carries its term too, so a Shift or Alt click
// (assets/activityfilter.js) can exclude it instead.
type activityGroup struct {
	Group       historyGroup
	Subject     string
	SubjectHref string
	Avatar      avatarView
	ActorHref   string
	ActorTerm   string
	Accent      projectAccent
	ProjectHref string
	ProjectTerm string
	KindLabel   string
	KindHref    string
	KindTerm    string
	ViaHref     string
	ViaTerm     string
	// Day is the reader's calendar day the row happened on, and DayKind
	// says whether that is today, yesterday or an older date. NewDay marks
	// the first row of a day, which draws the day's heading.
	Day     string
	DayKind string
	NewDay  bool
	// Badge names the action when the sentence cannot say it in words.
	Badge string
	// Run holds the rows a folded run counts, newest first, and RunSentence
	// words them as one; both are empty on a row that stands alone.
	Run         []activityGroup
	RunSentence template.HTML
}

// activityMore is a row's overflow menu: the raw entry and its JSON.
type activityMore struct {
	ID  string
	Raw rawOpener
}

// activityView is what the activity screen, and its live-update fragment,
// render. Both are built by buildActivityViewFor, so a row that arrives live
// is produced by the exact same grouping and wording as one that was already
// on the page at load.
type activityView struct {
	Groups []activityGroup
	Names  actorNames
	Cursor string
	Pager  pager
	Query  activityQuery
	// Bar is the filter bar, drawn on the full screen only.
	Bar *activityBar
	// Failed says the filter could not be answered, so the list is empty
	// for that reason rather than because nothing matched.
	Failed bool
	// Raw is the raw entry dialog the address asks for, drawn open.
	Raw *rawEntry
}

// RawOpener is the Raw control of one row, a link to this page of the feed
// with the row's dialog open.
func (v activityView) RawOpener(g activityGroup) rawOpener {
	return newRawOpener(v.Query.Href(v.Cursor), "", g.Group, false)
}

// More is the overflow menu of one row.
func (v activityView) More(g activityGroup) activityMore {
	raw := v.RawOpener(g)
	return activityMore{ID: "more-" + raw.ID, Raw: raw}
}

// NarrowestTerm is the term the no-match state offers to drop.
func (v activityView) NarrowestTerm() string {
	raw, _ := activityNarrowest(v.Query)
	return raw
}

// NarrowestHref is the feed without NarrowestTerm.
func (v activityView) NarrowestHref() string {
	_, href := activityNarrowest(v.Query)
	return href
}

// attachRaw draws the raw entry dialog the request names, when it names a
// row on this page.
func (v *activityView) attachRaw(open string) {
	seq, ok := rawGroupID(open, "")
	if !ok {
		return
	}
	for _, row := range v.Groups {
		for _, g := range append([]activityGroup{row}, row.Run...) {
			if g.Group.Latest().Entry.Seq == seq {
				v.Raw = newRawEntry(open, v.Query.Href(v.Cursor), g.Group, v.Names, g.Subject, g.SubjectHref)
				return
			}
		}
	}
}

// activityChoice is one kind of record the filter offers: the value the
// filter carries and the words the menu shows for it.
type activityChoice struct {
	Value string
	Label string
}

// activityKinds are the subject kinds the filter offers, in the order they
// read: every subject type the service records, from core's one list.
var activityKinds = kindChoices()

// kindChoices turns core's subject kinds into the menu's options.
func kindChoices() []activityChoice {
	kinds := core.AuditKinds()
	out := make([]activityChoice, len(kinds))
	for i, k := range kinds {
		out[i] = activityChoice{Value: k.Type, Label: k.Label}
	}
	return out
}

// showActivity renders recent tenant activity, newest first. A filter that
// cannot be answered is refused with the screen itself, the bar holding the
// expression and the reason under it, so the reader can fix the term rather
// than start again from an error page.
func (h *handler) showActivity(w http.ResponseWriter, r *http.Request) error {
	query, err := activityQueryFrom(r, h.readerZone(r))
	query = h.namedActors(r, query)
	data := activityView{Query: query}
	if err == nil {
		data, err = h.activityPage(r, query)
	}
	bar := newActivityBar(query, h.activityVocab(r), referrerProject(r))
	if err != nil {
		if !refusesFilter(err) {
			return err
		}
		bar.fail(err, h.badActivityTerm(r, query))
		data = activityView{Query: query, Bar: &bar, Failed: true}
		return h.renderStatus(w, r, core.KindOf(err).HTTPStatus(), "activity.html", "Activity", data)
	}
	data.Bar = &bar
	data.attachRaw(dialogOf(r).Open)
	return h.render(w, r, "activity.html", "Activity", data)
}

// namedActors writes every actor the filter names by identifier by handle
// instead, so the address, the pills and the links a reader shares say who
// rather than which ULID.
func (h *handler) namedActors(r *http.Request, q activityQuery) activityQuery {
	terms := q.terms()
	changed := false
	for i, t := range terms {
		id := termValue(t)
		if t.Key != "actor" || strings.HasPrefix(t.Value, "@") || strings.EqualFold(id, "me") {
			continue
		}
		a, err := h.svc.GetActor(r.Context(), id)
		if err != nil || a == nil || a.ID != id || a.Handle == "" {
			continue
		}
		raw := actorTerm(a.ID, a.Handle)
		if t.Negated {
			raw = query.NegationPrefix + raw
		}
		terms[i].Raw, changed = raw, true
	}
	if changed {
		q.Filter, q.Legacy = query.Join(terms), true
	}
	return q
}

// activityPage reads the page of the feed the request is on.
func (h *handler) activityPage(r *http.Request, query activityQuery) (activityView, error) {
	pos, err := locate(r, activityPageSize, func(cursor string, limit int) (int, string, error) {
		entries, next, err := h.scanAudit(r, query, cursor, limit)
		return len(entries), next, err
	})
	if err != nil {
		return activityView{}, err
	}
	data, err := h.buildActivityViewFor(r, query, pos.Cursor, activityPageSize)
	if err != nil {
		return activityView{}, err
	}
	data.Pager = data.Pager.counted(pos, activityPageSize)
	return data, nil
}

// badActivityTerm finds the term an expression was refused for: the first
// one the grammar refuses alone, or else the first one the service refuses
// alone, such as a project that does not exist. -1 when no single term is.
func (h *handler) badActivityTerm(r *http.Request, q activityQuery) int {
	terms := q.terms()
	for i, t := range terms {
		if _, err := queryParseActivity(t.Raw); err != nil {
			return i
		}
	}
	for i, t := range terms {
		_, _, err := h.svc.ListAudit(r.Context(), core.AuditFilter{Expr: t.Raw, Page: core.Page{Limit: 1}})
		if refusesFilter(err) {
			return i
		}
	}
	return -1
}

// refusesFilter reports whether an error is the filter's fault: a term the
// grammar cannot read, or one naming a project, task or person that is not
// there.
func refusesFilter(err error) bool {
	return core.IsKind(err, core.KindInvalid) || core.IsKind(err, core.KindNotFound)
}

// activityVocab gathers what the bar names terms with. The facets are a
// nicety: a reader they cannot be read for still gets a working bar.
func (h *handler) activityVocab(r *http.Request) activityVocab {
	v := activityVocab{style: h.readerStyle(r), now: time.Now(), lookup: func(id string) *core.Actor {
		a, err := h.svc.GetActor(r.Context(), id)
		if err != nil {
			return nil
		}
		return a
	}}
	if facets, err := h.svc.AuditFacets(r.Context()); err == nil {
		v.facets = facets
	}
	if projects, _, err := h.allProjects(r, true); err == nil {
		v.projects = projects
	}
	if me, ok := core.ActorFrom(r.Context()); ok && me != nil {
		if full, err := h.svc.GetActor(r.Context(), me.ID); err == nil && full != nil {
			v.me = full
		} else {
			v.me = me
		}
	}
	return v
}

// referrerProject is the key of the project screen the reader came from, so
// the bar can offer that project as a preset.
func referrerProject(r *http.Request) string {
	ref, err := url.Parse(r.Referer())
	if err != nil || (ref.Host != "" && ref.Host != r.Host) {
		return ""
	}
	rest, ok := strings.CutPrefix(ref.Path, RouteProjects+"/")
	if !ok {
		return ""
	}
	key, _, _ := strings.Cut(rest, "/")
	key, err = url.PathUnescape(key)
	if err != nil {
		return ""
	}
	return key
}

// showActivityFeed renders only the row list, newest first, with no cursor:
// the fragment a page with live.js loaded fetches after its WebSocket
// connection says something changed. It shares buildActivityViewFor with the
// full screen and executes the very block that screen uses for its rows, so
// there is exactly one implementation of what a row looks like, on load and
// live alike. It reads the same filter from its own query string, which the
// page passes along, so a live update never widens a feed the reader
// narrowed.
func (h *handler) showActivityFeed(w http.ResponseWriter, r *http.Request) error {
	query, err := activityQueryFrom(r, h.readerZone(r))
	if err != nil {
		return err
	}
	data, err := h.buildActivityViewFor(r, h.namedActors(r, query), "", activityPageSize)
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

// buildActivityViewFor loads a page of tenant audit entries and folds them
// into the same grouped, sentence-rendered rows history.go builds for one
// task's history, generalised across every subject the entries name. See
// groupHistory and continuesChain for the grouping rule: two hops must share
// a subject before they may chain, since a tenant-wide stream, unlike one
// task's own trail, interleaves many subjects.
//
// The project every row carries is resolved from one ListProjects call for
// the whole page, not one lookup per row: a mixed feed can have dozens of
// rows naming a handful of lists, and this is the same map, built the same
// way, that tasks.go hands the task list for its own accent stripes.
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

	rows := make([]historyRow, len(entries))
	for i, entry := range entries {
		rows[len(entries)-1-i] = historyRow{Entry: entry, Changed: changedFields(entry)}
	}
	groups := groupHistory(rows)

	page := activity.NewPage(r.Context(), h.svc, projects, entries)
	names := actorNamesFrom(page, h.actorHandles(r))
	data := activityView{
		Groups: make([]activityGroup, len(groups)), Cursor: cursor,
		Pager: newPager(r, RouteActivity, next, len(groups), "entries"),
		Names: names, Query: query,
	}
	if query.Filter != "" {
		data.Pager.Params.Set(activityFilterParam, query.Filter)
	}
	for i, g := range groups {
		data.Groups[len(groups)-1-i] = h.activityRow(query, page, accents, g)
	}
	markDays(data.Groups, time.Now(), h.readerZone(r))
	data.Groups = foldRuns(page, names, data.Groups)
	return data, nil
}

// activityRow is one group as the feed draws it.
func (h *handler) activityRow(query activityQuery, page *activity.Page, accents map[string]projectAccent, g historyGroup) activityGroup {
	entry := g.Latest().Entry
	subject := page.Subject(entry)
	row := activityGroup{Group: g, Subject: subject.Label, SubjectHref: subject.Link,
		Avatar: newAvatar(entry.ActorID, "", page.ActorLabel(entry.ActorID), "avatar")}
	if entry.ActorID != "" {
		handle := ""
		if a := page.Actor(entry.ActorID); a != nil {
			handle = a.Handle
			row.Avatar.Digest = a.AvatarImage
		}
		row.ActorTerm = actorTerm(entry.ActorID, handle)
		row.ActorHref = query.with(row.ActorTerm).Href("")
	}
	projectID := entry.ProjectID
	if projectID == "" {
		projectID = subject.ProjectID
	}
	row.Accent = accents[projectID]
	if row.Accent.Key != "" {
		row.ProjectTerm = queryQuote("project", row.Accent.Key)
		row.ProjectHref = query.with(row.ProjectTerm).Href("")
	}
	if k, ok := core.AuditKindOf(entry.SubjectType); ok {
		row.KindLabel = k.Label
		row.KindTerm = "kind:" + k.Type
		row.KindHref = query.with(row.KindTerm).Href("")
	}
	if !activity.Worded(entry.Action) {
		row.Badge = core.AuditActionLabel(entry.Action)
	}
	vias := viaTerms(entry.Via)
	row.ViaTerm = vias[len(vias)-1]
	row.ViaHref = query.WithVia(entry.Via)
	return row
}

// markDays sets each row's calendar day in loc and marks the first row of
// each day, so the list can head it Today, Yesterday or with its date.
func markDays(groups []activityGroup, now time.Time, loc *time.Location) {
	if loc == nil {
		loc = time.UTC
	}
	today := startOfDay(now, loc)
	yesterday := today.AddDate(0, 0, -1)
	prev := ""
	for i := range groups {
		at := groups[i].Group.Latest().Entry.OccurredAt.In(loc)
		day := at.Format(time.DateOnly)
		groups[i].Day, groups[i].NewDay = day, day != prev
		switch {
		case !at.Before(today):
			groups[i].DayKind = "today"
		case !at.Before(yesterday):
			groups[i].DayKind = "yesterday"
		default:
			groups[i].DayKind = "date"
		}
		prev = day
	}
}

// foldRuns folds back-to-back rows one actor made into one row that counts
// them (activity.Page.SameRun), within a day, so a burst of work reads as one
// line with its entries a toggle away. rows are newest first.
func foldRuns(page *activity.Page, names actorNames, rows []activityGroup) []activityGroup {
	var out []activityGroup
	for _, row := range rows {
		if n := len(out); n > 0 && !row.NewDay {
			head := &out[n-1]
			last := head.Group.Latest().Entry
			if len(head.Run) > 0 {
				last = head.Run[len(head.Run)-1].Group.Latest().Entry
			}
			if page.SameRun(last, row.Group.Latest().Entry) {
				if len(head.Run) == 0 {
					head.Run = []activityGroup{*head}
				}
				head.Run = append(head.Run, row)
				continue
			}
		}
		out = append(out, row)
	}
	for i := range out {
		if len(out[i].Run) > 0 {
			summarizeRun(page, names, &out[i])
		}
	}
	return out
}

// summarizeRun words a folded row and keeps only the facts every row it
// counts shares.
func summarizeRun(page *activity.Page, names actorNames, head *activityGroup) {
	esc := template.HTMLEscapeString
	entries := make([]core.AuditEntry, len(head.Run))
	for i, g := range head.Run {
		entries[len(head.Run)-1-i] = g.Group.Latest().Entry
	}
	first := entries[0]
	actor := "The system"
	if first.ActorID != "" {
		actor = esc(names.Label(first.ActorID))
		if head.ActorHref != "" {
			actor = `<a class="who-link" href="` + esc(head.ActorHref) + `" title="` + actor + `">` + actor + `</a>`
		}
	}
	subject := func(s activity.Subject) string {
		if s.Link == "" {
			return esc(s.Label)
		}
		return `<a href="` + esc(s.Link) + `" title="` + esc(s.Label) + `">` + esc(s.Label) + `</a>`
	}
	head.RunSentence = template.HTML(page.RunSentence(actor, subject, entries, esc)) // #nosec G203 -- every dynamic piece is escaped above or by RunSentence
	for _, g := range head.Run[1:] {
		if g.Group.Latest().Entry.Action != first.Action {
			head.Badge = ""
		}
		if g.KindTerm != head.KindTerm {
			head.KindLabel, head.KindHref, head.KindTerm = "", "", ""
		}
		if g.ProjectTerm != head.ProjectTerm {
			head.Accent, head.ProjectHref, head.ProjectTerm = projectAccent{}, "", ""
		}
	}
}

// scanAudit reads one page of audit entries and reports the cursor to resume
// from. The whole filter is handed to the store as the expression, so a page
// the store answers whole is a page whose cursor is the store's own.
func (h *handler) scanAudit(r *http.Request, query activityQuery, cursor string, limit int) ([]core.AuditEntry, string, error) {
	return h.svc.ListAudit(r.Context(), core.AuditFilter{Expr: query.Filter, Page: core.Page{
		Cursor: cursor, Sort: "seq", Direction: core.Descending, Limit: limit,
	}})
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
