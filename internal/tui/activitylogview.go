// SPDX-License-Identifier: AGPL-3.0-or-later

package tui

import (
	"strconv"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/output"
	"github.com/heliopsy/tix/internal/query"
)

// activityTimeWidth and activityActorWidth are the widths of the two
// columns every stored-log row starts with, so summaries line up.
const (
	activityTimeWidth  = 16
	activityActorWidth = 14
)

// activityChrome is how many body lines the stored-log view spends around
// its rows: the filter heading, the line above the rows, and the selected
// entry's detail where the body has room for it.
func activityChrome(body int) int {
	if body >= 14 {
		return 6
	}
	return 3
}

// activityLogLines renders the stored log: the filter in force, the rows
// oldest at the top and newest at the bottom, and what the selected row
// records in full.
func (m Model) activityLogLines(layout Layout) []string {
	lines := []string{m.fit("  " + m.activityHeading()), m.activityNotice()}
	if empty := m.activityLogEmpty(); !empty.Zero() {
		return append(lines, m.emptyLines(empty)...)
	}
	chrome := activityChrome(layout.BodyHeight)
	all := m.activityLogRows()
	total := len(all)
	rows := VisibleRows(max(1, layout.BodyHeight-chrome), total)
	offset := ScrollWindow(m.activityOff, m.activitySel, rows, total)
	lines = append(lines, m.activityTopLine(offset))
	for i := offset; i < total && i < offset+rows; i++ {
		lines = append(lines, m.fit(m.activityRowLine(all[i], i == m.activitySel)))
	}
	if hint := ScrollHint(offset, rows, total); hint != "" {
		lines = append(lines, m.theme.Dim.Render("  "+hint))
	}
	if chrome > 3 {
		if e, ok := m.selectedActivityEntry(); ok {
			lines = append(lines, m.theme.Bar.Render(strings.Repeat(InputRule, max(1, m.width))))
			for _, l := range m.activityDetail(e) {
				lines = append(lines, m.fit(l))
			}
		}
	}
	return lines
}

// activityHeading names the filter in force as its terms, each key quiet and
// each value marked, a project in its own colour and an excluded term in the
// error colour, or says that everything is shown.
func (m Model) activityHeading() string {
	if strings.TrimSpace(m.activityFilterText) == "" {
		return m.theme.Header.Render("All activity") + m.theme.Dim.Render("   / to filter")
	}
	parts := []string{m.theme.Header.Render("Activity")}
	for _, t := range query.Terms(m.activityFilterText) {
		parts = append(parts, m.activityTermChip(t))
	}
	return strings.Join(parts, "  ") + m.theme.Dim.Render("   C clears")
}

// activityTermChip renders one term of the filter heading.
func (m Model) activityTermChip(t query.Term) string {
	if t.Key == "" || t.Key == "assignee" {
		return m.theme.Ref.Render(output.Sanitize(t.Raw))
	}
	key := strings.TrimPrefix(strings.SplitN(t.Raw, ":", 2)[0], query.NegationPrefix)
	sign, keyStyle := "", m.theme.Dim
	if t.Negated {
		sign, keyStyle = "not ", m.theme.Error
	}
	value := m.theme.Ref.Render(output.Sanitize(t.Value))
	if t.Key == "project" {
		if p, ok := m.projectByKey(t.Value); ok {
			value = m.theme.Project(p.Color).Render(ProjectGlyph(p) + " " + output.ShowKey(p.Key))
		}
	}
	return keyStyle.Render(sign+key+":") + value
}

// activityNotice is the line under the heading: why the last read failed, or
// nothing.
func (m Model) activityNotice() string {
	if m.actLog.err != "" && m.actLog.loaded {
		return m.fit(m.theme.Error.Render("  ✗ " + output.Sanitize(m.actLog.err)))
	}
	return ""
}

// activityTopLine is the line above the rows: an older page being read, the
// start of the log, or how to reach what is older.
func (m Model) activityTopLine(offset int) string {
	switch {
	case m.actLog.backward:
		return m.theme.Dim.Render("  ↑ loading older entries…")
	case offset > 0:
		return ""
	case m.actLog.older == "":
		return m.theme.Dim.Render("  ─ start of the log ─")
	}
	return m.theme.Dim.Render("  ↑ older entries load at the top")
}

// activityLogEmpty decides what the stored-log view says when it draws no
// row: still reading, a read that failed, a filter nothing matches, or a log
// with nothing in it.
func (m Model) activityLogEmpty() EmptyState {
	switch {
	case len(m.actLog.entries) > 0:
		return EmptyState{}
	case !m.actLog.loaded && m.actLog.err != "":
		return EmptyState{Title: "The activity log could not be read.", Hint: output.Sanitize(m.actLog.err)}
	case !m.actLog.loaded:
		return EmptyState{Title: "Reading the activity log…"}
	case m.activityFilterText != "":
		return EmptyState{Title: "Nothing in the log matches the filter.",
			Hint: "Press C to clear the filter, or / to change it."}
	}
	return EmptyState{Title: "Nothing is recorded yet.", Hint: "New changes appear here as they are made."}
}

// activityRowLine draws one row of the stored log: an entry, a folded run
// worded as one sentence with how many entries it holds and whether they are
// shown, or an entry of an open run, indented under it.
func (m Model) activityRowLine(row activityRow, selected bool) string {
	e := m.actLog.entries[row.hi]
	actor, summary := activityWho(e)
	count := ""
	switch {
	case row.run != nil:
		marker := "▸ "
		if m.actLog.open[row.run.FirstSeq] {
			marker = "▾ "
		}
		_, summary = activityWhoSaid(e.Display.Actor, row.run.Summary)
		summary, count = marker+summary, runEntries(row.run.Count)
	case row.member:
		summary = "  · " + summary
	}
	return m.activityEntryLine(e, actor, summary, count, selected)
}

// activityEntryLine draws one stored entry the way the web Activity screen
// reads it: when, who, the sentence, the project in its colour and the
// channel, the last two kept at the right edge after count, what a folded
// row holds, when there is one.
func (m Model) activityEntryLine(e core.AuditEntry, actor, summary, count string, selected bool) string {
	when := pad(m.activityWhen(e.OccurredAt), activityTimeWidth)
	head := SelectionMarker(selected) + when + pad(Truncate(actor, activityActorWidth-1), activityActorWidth)
	project, projectText := m.activityProjectTag(e)
	channel := activityChannel(e.Via)
	tail := channel
	if projectText != "" {
		tail = projectText + "  " + channel
	}
	if count != "" {
		tail = count + "  " + tail
	}
	room := max(0, m.width-lipgloss.Width(head)-lipgloss.Width(tail)-2)
	summary = Truncate(summary, room)
	gap := strings.Repeat(" ", max(1, room-lipgloss.Width(summary)+1))
	if selected {
		return m.selection().Render(Truncate(head+summary+gap+tail, m.width))
	}
	styledTail := m.theme.Dim.Render(channel)
	if projectText != "" {
		styledTail = project + "  " + styledTail
	}
	if count != "" {
		styledTail = m.theme.Ref.Render(count) + "  " + styledTail
	}
	return m.theme.Dim.Render(SelectionMarker(false)+when) + m.theme.Header.Render(pad(Truncate(actor, activityActorWidth-1), activityActorWidth)) +
		summary + gap + styledTail
}

// activityWhen is the clock for today and the day with the clock before it,
// because the stored log runs back past today where a live tail never did.
func (m Model) activityWhen(t time.Time) string {
	loc := m.timeStyle.Location()
	if loc == nil {
		loc = time.Local
	}
	now := m.now().In(loc)
	local := t.In(loc)
	if local.Year() == now.Year() && local.YearDay() == now.YearDay() {
		return m.timeStyle.Clock(t)
	}
	return m.timeStyle.DayMonth(local) + " " + m.timeStyle.Clock(t)
}

// activityWho splits an entry's sentence into who did it and what they did,
// so the actor can stand in its own column.
func activityWho(e core.AuditEntry) (string, string) {
	d := e.Display
	if d == nil {
		subject := e.SubjectType
		if e.SubjectID != "" {
			subject += " " + shortID(e.SubjectID)
		}
		return shortID(e.ActorID), core.AuditActionLabel(e.Action) + " " + subject
	}
	return activityWhoSaid(d.Actor, d.Summary)
}

// activityWhoSaid splits a sentence the server worded into who did it and
// what they did.
func activityWhoSaid(actor *core.AuditActor, sentence string) (string, string) {
	if actor == nil {
		return "system", sentence
	}
	if rest, ok := strings.CutPrefix(sentence, actor.Name+" "); ok {
		return actor.Name, rest
	}
	return actor.Name, sentence
}

// activityProjectTag is the project an entry belongs to, styled in the
// project's colour, and the same words unstyled for measuring.
func (m Model) activityProjectTag(e core.AuditEntry) (string, string) {
	if e.Display == nil || e.Display.Project == nil {
		return "", ""
	}
	p := core.Project{ID: e.Display.Project.ID, Key: e.Display.Project.Key, Color: e.Display.Project.Color}
	if listed, ok := m.projectByKey(p.Key); ok {
		p = listed
	}
	text := ProjectGlyph(p) + " " + output.ShowKey(p.Key)
	return m.theme.Project(p.Color).Render(text), text
}

// activityChannel is the channel an entry arrived through, with the token's
// name when one was used.
func activityChannel(v core.Via) string {
	v = v.Known()
	if v.Kind == core.ViaUnknown {
		return ""
	}
	if v.TokenName != "" {
		return string(v.Kind) + " · " + v.TokenName
	}
	return string(v.Kind)
}

// activityDetail is what the selected entry records beyond its row: the full
// time, the action and its sequence, the task, the project, who did it and
// through what.
func (m Model) activityDetail(e core.AuditEntry) []string {
	first := []string{
		m.theme.Header.Render(core.AuditActionLabel(e.Action)),
		m.theme.Dim.Render(e.Action),
		m.timeStyle.Full(e.OccurredAt),
		m.theme.Dim.Render("#" + strconv.FormatInt(e.Seq, 10)),
	}
	var second []string
	if d := e.Display; d != nil {
		if d.Task != nil {
			second = append(second, m.theme.Ref.Render(d.Task.Ref)+" "+output.Sanitize(d.Task.Title))
		} else if d.SubjectLabel != "" {
			second = append(second, d.KindLabel+": "+output.Sanitize(d.SubjectLabel))
		}
		if d.Project != nil {
			_, tag := m.activityProjectTag(e)
			second = append(second, "in "+tag+" "+output.Sanitize(d.Project.Name))
		}
		if d.Actor != nil {
			who := "by " + d.Actor.Name
			if d.Actor.Handle != "" && d.Actor.Handle != d.Actor.Name {
				who += " (@" + d.Actor.Handle + ")"
			}
			if d.Actor.Kind == core.ActorAgent {
				who += ", an agent"
			}
			second = append(second, who)
		}
	}
	second = append(second, "via "+output.ViaLabel(e.Via))
	if e.Source != "" {
		second = append(second, "source "+strings.ToLower(e.Source.Label()))
	}
	sep := m.theme.Dim.Render("  ·  ")
	return []string{"  " + strings.Join(first, sep), "  " + strings.Join(second, sep)}
}
