// SPDX-License-Identifier: AGPL-3.0-or-later

package tui

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/output"
	"github.com/heliopsy/tix/internal/query"
)

// activityPage is how many stored entries one read of the activity view asks
// for, the newest page when it opens and each older page as it scrolls up.
// Asked to fold, the server may return a few more to finish a run.
const activityPage = 100

// activityLog is the stored log the activity view draws for a reader who may
// read it: the entries the filter selects, oldest first, read a page at a
// time from the newest backwards, with new entries read as events announce
// them.
type activityLog struct {
	entries []core.AuditEntry
	// older is the cursor of the page before the oldest entry held, empty
	// once the start of the log is reached.
	older string
	// gen names the filter a read was made for, so a page that arrives after
	// the filter changed is dropped rather than mixed in.
	gen    int
	loaded bool
	// reading and backward are the newest-page and older-page reads in
	// flight; stale says an event arrived while the newest page was being
	// read, so it is read again once that read lands.
	reading  bool
	backward bool
	stale    bool
	// held counts the events that may have added entries while paused.
	held int
	err  string
	// open holds the runs the reader unfolded, by their first sequence.
	open map[int64]bool
	// facets is the vocabulary the filter bar completes from, read once.
	facets      *core.AuditFacets
	askedFacets bool
}

// activityPageMsg carries one page of the stored log, newest first as the
// service returns it.
type activityPageMsg struct {
	gen     int
	older   bool
	entries []core.AuditEntry
	next    string
	err     error
}

// activityFacetsMsg carries the audit vocabulary the filter bar completes from.
type activityFacetsMsg struct {
	facets *core.AuditFacets
	err    error
}

// readsActivityLog reports whether the activity view draws the stored log.
// A reader who may not read the audit log keeps the live tail of this session.
func (m Model) readsActivityLog() bool { return m.svc != nil && m.mayPerform("ListAudit") }

// activityScope is the filter the view opens with from where the reader
// stands: the task they are reading, or the project whose board or settings
// are open. Anywhere else keeps the filter already in force.
func (m Model) activityScope() string {
	switch {
	case m.view == viewDetail && m.detail != nil && m.detail.task.Ref != "":
		return "task:" + output.ShowRef(m.detail.task.Ref)
	case m.view == viewProject && m.setup != nil && m.setup.project.Key != "":
		return "project:" + output.ShowKey(m.setup.project.Key)
	case m.view == viewBoard && m.project.Key != "":
		return "project:" + output.ShowKey(m.project.Key)
	}
	return ""
}

// activityQuery is the audit listing one read asks for: the filter as typed,
// for the server to parse and resolve, newest first, with the display words.
func (m Model) activityQuery(cursor string) core.AuditFilter {
	return core.AuditFilter{
		Expr: m.activityFilterText, Display: true, Fold: true,
		Page: core.Page{Limit: activityPage, Cursor: cursor, Sort: "seq", Direction: core.Descending},
	}
}

// readActivity reads the newest page, or the page before the oldest held.
func (m Model) readActivity(older bool) tea.Cmd {
	cursor := ""
	if older {
		cursor = m.actLog.older
	}
	svc, ctx, f, gen := m.svc, m.ctx, m.activityQuery(cursor), m.actLog.gen
	return func() tea.Msg {
		entries, next, err := svc.ListAudit(ctx, f)
		return activityPageMsg{gen: gen, older: older, entries: entries, next: next, err: err}
	}
}

// reloadActivity drops what the view holds and reads the newest page for the
// filter in force, and the vocabulary the filter bar offers the first time.
func (m Model) reloadActivity() (Model, tea.Cmd) {
	facets, asked := m.actLog.facets, m.actLog.askedFacets
	m.actLog = activityLog{gen: m.actLog.gen + 1, reading: true, facets: facets, askedFacets: asked}
	m.activityHeld, m.activitySel, m.activityOff = nil, 0, 0
	cmds := []tea.Cmd{m.readActivity(false)}
	if !asked && m.mayPerform("AuditFacets") {
		m.actLog.askedFacets = true
		svc, ctx := m.svc, m.ctx
		cmds = append(cmds, func() tea.Msg {
			facets, err := svc.AuditFacets(ctx)
			return activityFacetsMsg{facets: facets, err: err}
		})
	}
	return m, tea.Batch(cmds...)
}

// readNewestActivity reads the newest page again to pick up what was written
// since, or marks the read in flight as stale so it is repeated when it lands.
func (m Model) readNewestActivity() (Model, tea.Cmd) {
	if m.actLog.reading {
		m.actLog.stale = true
		return m, nil
	}
	m.actLog.reading = true
	return m, m.readActivity(false)
}

// readOlderActivity reads the page before the oldest entry held, once, when
// there is one.
func (m Model) readOlderActivity() (Model, tea.Cmd) {
	if !m.readsActivityLog() || !m.actLog.loaded || m.actLog.older == "" || m.actLog.backward {
		return m, nil
	}
	m.actLog.backward = true
	return m, m.readActivity(true)
}

// followActivityEvent reads the newest page again when a live event may have
// written an entry the filter selects, while the activity view is open on the
// stored log. A paused view counts the event instead.
func (m Model) followActivityEvent(e core.Event) (Model, tea.Cmd) {
	if m.view != viewActivity || !m.readsActivityLog() || !m.actLog.loaded || !m.activityMayMatch(e) {
		return m, nil
	}
	if m.activityPaused {
		m.actLog.held++
		return m, nil
	}
	return m.readNewestActivity()
}

// activityMayMatch answers the part of the filter an event can answer for
// itself: its kind, channel and token, and its project where the key is one
// this session has listed. Everything else, actors named by handle, tasks by
// reference and words in a snapshot, is the server's to answer, so an event
// that passes here is read back from the log rather than guessed at.
func (m Model) activityMayMatch(e core.Event) bool {
	f := m.activityFilter
	local := query.ActivityFilter{
		Kinds: f.Kinds, Vias: f.Vias, Tokens: f.Tokens,
		Exclude: query.ActivityExclusion{Kinds: f.Exclude.Kinds, Vias: f.Exclude.Vias, Tokens: f.Exclude.Tokens},
	}
	if !local.Matches(EventRow(e)) {
		return false
	}
	if e.ProjectID == "" {
		return true
	}
	key, known := m.projectKeyOf(e.ProjectID)
	if !known {
		return true
	}
	for _, x := range f.Exclude.Projects {
		if strings.EqualFold(x, key) || x == e.ProjectID {
			return false
		}
	}
	if len(f.Projects) == 0 {
		return true
	}
	for _, p := range f.Projects {
		if strings.EqualFold(p, key) || p == e.ProjectID {
			return true
		}
		if _, listed := m.projectByKey(p); !listed {
			return true
		}
	}
	return false
}

// projectKeyOf is the key of a project this session has listed.
func (m Model) projectKeyOf(id string) (string, bool) {
	for _, p := range m.projects {
		if p.ID == id {
			return p.Key, true
		}
	}
	if m.project.ID == id && id != "" {
		return m.project.Key, true
	}
	return "", false
}

// projectByKey finds a listed project by its key, ignoring case.
func (m Model) projectByKey(key string) (core.Project, bool) {
	for _, p := range m.projects {
		if strings.EqualFold(p.Key, key) {
			return p, true
		}
	}
	if m.project.Key != "" && strings.EqualFold(m.project.Key, key) {
		return m.project, true
	}
	return core.Project{}, false
}

// onActivityPage installs a page of the stored log: the first page, an older
// page above what is held, or the newest page's entries not yet held below it.
func (m Model) onActivityPage(msg activityPageMsg) (Model, tea.Cmd) {
	if msg.gen != m.actLog.gen {
		return m, nil
	}
	if msg.older {
		m.actLog.backward = false
	} else {
		m.actLog.reading = false
	}
	if msg.err != nil {
		m.actLog.err = msg.err.Error()
		m.actLog.stale = false
		return m, nil
	}
	m.actLog.err = ""
	page := slices.Clone(msg.entries)
	slices.Reverse(page)
	switch {
	case msg.older:
		m = m.prependActivity(page, msg.next)
	case !m.actLog.loaded:
		m.actLog.entries, m.actLog.older, m.actLog.loaded = page, msg.next, true
		m = m.reselectActivity(true)
	default:
		m = m.appendActivity(page, msg.next)
	}
	if m.actLog.stale && !msg.older {
		m.actLog.stale = false
		return m.readNewestActivity()
	}
	return m, nil
}

// appendActivity adds the entries of a newest page that are newer than every
// entry held. A page with nothing in common with what is held means more was
// written than one page carries, so the page replaces what is held. An entry
// already held takes the page's display, since a run it is in may have grown.
func (m Model) appendActivity(page []core.AuditEntry, next string) Model {
	held := slices.Clone(m.actLog.entries)
	following := m.activitySel >= m.activityLen()-1
	var newest int64
	if len(held) > 0 {
		newest = held[len(held)-1].Seq
	}
	bySeq := make(map[int64]*core.AuditDisplay, len(page))
	var fresh []core.AuditEntry
	for _, e := range page {
		if e.Seq > newest {
			fresh = append(fresh, e)
		} else {
			bySeq[e.Seq] = e.Display
		}
	}
	for i := range held {
		if d, ok := bySeq[held[i].Seq]; ok {
			held[i].Display = d
		}
	}
	if len(held) > 0 && len(fresh) == len(page) && next != "" {
		m.actLog.entries, m.actLog.older = page, next
		return m.reselectActivity(true)
	}
	held = append(held, fresh...)
	m.actLog.entries = held
	return m.reselectActivity(following)
}

// prependActivity adds an older page above what is held, keeping the
// selection on the entry it was on.
func (m Model) prependActivity(page []core.AuditEntry, next string) Model {
	var oldest int64
	if len(m.actLog.entries) > 0 {
		oldest = m.actLog.entries[0].Seq
	}
	var earlier []core.AuditEntry
	for _, e := range page {
		if oldest == 0 || e.Seq < oldest {
			earlier = append(earlier, e)
		}
	}
	before := m.activityLen()
	m.actLog.entries = append(earlier, m.actLog.entries...)
	m.actLog.older = next
	added := m.activityLen() - before
	m.activitySel += added
	m.activityOff += added
	return m.reselectActivity(false)
}

// selectedActivityEntry is the stored entry the selection is on, the newest
// of a folded run.
func (m Model) selectedActivityEntry() (core.AuditEntry, bool) {
	row, ok := m.selectedActivityRow()
	if !ok {
		return core.AuditEntry{}, false
	}
	return m.actLog.entries[row.hi], true
}

// AuditEntryJSON is one audit entry as pretty-printed JSON, the shape the API
// returns.
func AuditEntryJSON(e core.AuditEntry) (string, error) {
	raw, err := json.MarshalIndent(e, "", "  ")
	if err != nil {
		return "", fmt.Errorf("encoding audit entry %d: %w", e.Seq, err)
	}
	return string(raw), nil
}

// activityLogCount is what the status bar says the view holds, and whether
// the log runs further back than what has been read.
func (m Model) activityLogCount() string {
	count := fmt.Sprintf("%d entries", len(m.actLog.entries))
	if m.activityFilterText != "" {
		count = fmt.Sprintf("%d matching entries", len(m.actLog.entries))
	}
	if m.actLog.older != "" {
		return count + ", older above"
	}
	return count
}
