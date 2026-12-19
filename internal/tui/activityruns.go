// SPDX-License-Identifier: AGPL-3.0-or-later

package tui

import (
	"strconv"

	"github.com/heliopsy/tix/internal/core"
)

// activityRow is one line of the stored-log view: an entry alone, a run of
// back-to-back work folded into one counted row, or one entry of an open run
// drawn under that row. lo and hi bound the entries it stands for, oldest
// first, both included.
type activityRow struct {
	lo, hi int
	run    *core.AuditRun
	member bool
}

// runOf is the run the server says an entry belongs to, or nil.
func runOf(e core.AuditEntry) *core.AuditRun {
	if e.Display == nil || e.Display.Run == nil || e.Display.Run.Count < 2 {
		return nil
	}
	return e.Display.Run
}

// activityLogRows folds the held entries into the rows the view draws: the
// adjacent entries the server marked as one run (activity.Page.Fold) become
// one row, followed by each of its entries when the reader opened it.
func (m Model) activityLogRows() []activityRow {
	entries := m.actLog.entries
	out := make([]activityRow, 0, len(entries))
	for i := 0; i < len(entries); {
		j := i
		if r := runOf(entries[i]); r != nil {
			for j+1 < len(entries) && runOf(entries[j+1]) != nil && runOf(entries[j+1]).FirstSeq == r.FirstSeq {
				j++
			}
		}
		if j == i {
			out = append(out, activityRow{lo: i, hi: i})
			i++
			continue
		}
		r := runOf(entries[j])
		out = append(out, activityRow{lo: i, hi: j, run: r})
		if m.actLog.open[r.FirstSeq] {
			for k := i; k <= j; k++ {
				out = append(out, activityRow{lo: k, hi: k, member: true})
			}
		}
		i = j + 1
	}
	return out
}

// selectedActivityRow is the row the selection is on.
func (m Model) selectedActivityRow() (activityRow, bool) {
	rows := m.activityLogRows()
	if m.activitySel < 0 || m.activitySel >= len(rows) {
		return activityRow{}, false
	}
	return rows[m.activitySel], true
}

// toggleActivityRun opens the run the selection is on, or folds it again,
// keeping the selection on the run's own row.
func (m Model) toggleActivityRun() Model {
	row, ok := m.selectedActivityRow()
	if !ok {
		return m
	}
	run := row.run
	if row.member {
		run = runOf(m.actLog.entries[row.lo])
	}
	if run == nil {
		return m
	}
	if m.actLog.open == nil {
		m.actLog.open = map[int64]bool{}
	}
	if m.actLog.open[run.FirstSeq] {
		delete(m.actLog.open, run.FirstSeq)
	} else {
		m.actLog.open[run.FirstSeq] = true
	}
	for i, r := range m.activityLogRows() {
		if r.run != nil && r.run.FirstSeq == run.FirstSeq {
			m.activitySel = i
			break
		}
	}
	return m.reselectActivity(false)
}

// runEntries is how a folded row counts what it holds, the words the web
// Activity screen's toggle uses.
func runEntries(n int) string {
	if n == 1 {
		return "1 entry"
	}
	return strconv.Itoa(n) + " entries"
}
