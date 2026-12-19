// SPDX-License-Identifier: AGPL-3.0-or-later

package web

import (
	"html/template"
	"time"

	"github.com/heliopsy/tix/internal/activity"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/i18n"
)

// meaningfulFields drops the noisy bookkeeping fields from a changed-field
// list, preserving order.
func meaningfulFields(fields []string) []string { return activity.MeaningfulFields(fields) }

// historyGroup is what one line of the history view renders: a single user
// action, which may have produced more than one audit entry.
//
// completeTask (tasks.go) walks a workflow path one hop at a time, and the
// service correctly writes one audit entry per hop -- each hop is a real,
// individually authorized transition, so it earns its own row in the ledger.
// But a reader who clicked "complete" once did one thing, not three, so a
// chain of task.transition entries where each hop's start matches the
// previous hop's end is folded into a single group here rather than shown as
// unrelated rows.
type historyGroup struct {
	Hops       []historyRow // chronological order, oldest first
	Sentence   string
	Verb       string
	Source     core.Source
	OccurredAt time.Time
}

// Latest is the entry a group's row is keyed and time-stamped by: the most
// recent hop, since that is when the action, as the reader experienced it,
// finished.
func (g historyGroup) Latest() historyRow { return g.Hops[len(g.Hops)-1] }

// groupHistory turns a task's audit trail, oldest first, into the rows a
// reader sees. A run of task.transition entries by the same actor chains
// into one group exactly when each hop's starting status is the previous
// hop's ending status: that is what "one click walked a multi-hop path"
// looks like in the data, and it is the only condition under which entries
// are merged. Anything else, including two genuinely separate transitions
// that happen to share a minute, stays on its own row.
func groupHistory(rows []historyRow) []historyGroup {
	var groups []historyGroup
	for _, row := range rows {
		if continuesChain(groups, row) {
			groups[len(groups)-1].Hops = append(groups[len(groups)-1].Hops, row)
			groups[len(groups)-1].OccurredAt = row.Entry.OccurredAt
			groups[len(groups)-1].Source = row.Entry.Source
			continue
		}
		groups = append(groups, historyGroup{
			Hops: []historyRow{row}, Source: row.Entry.Source, OccurredAt: row.Entry.OccurredAt,
		})
	}
	for i := range groups {
		groups[i].Verb = actionVerb(groups[i].Latest().Entry.Action)
	}
	return groups
}

// maxHopGap bounds how far apart two hops of one chain may occur.
// completeTask (tasks.go) issues every hop of a path from the same request,
// in a tight loop with no user think-time between them, so genuine hops of
// one click land milliseconds apart. Without this bound, an actor completing
// a task and later reopening it -- two distinct clicks -- would chain into
// one another whenever the reopen's path happened to retrace the complete's,
// since status continuity alone cannot tell "one request" from "the same
// path walked twice".
const maxHopGap = 5 * time.Second

// continuesChain reports whether row is the next hop of the open group at
// the end of groups: the same subject, the same actor, the same transition
// action, its starting status equal to the previous hop's ending status, and
// close enough in time to plausibly be the same request.
//
// The subject check is not needed by attachHistory's own caller, since a
// single task's audit trail already shares one subject throughout, but it is
// required once the same grouping runs over the tenant-wide activity feed
// (activity.go), whose rows interleave many different subjects: without it,
// two unrelated tasks whose statuses and timing happened to line up could
// chain into one row.
func continuesChain(groups []historyGroup, row historyRow) bool {
	if len(groups) == 0 || row.Entry.Action != "task.transition" {
		return false
	}
	last := groups[len(groups)-1].Latest()
	if last.Entry.Action != "task.transition" || last.Entry.ActorID != row.Entry.ActorID {
		return false
	}
	if last.Entry.Via.Known().Kind != row.Entry.Via.Known().Kind {
		return false
	}
	if last.Entry.SubjectType != row.Entry.SubjectType || last.Entry.SubjectID != row.Entry.SubjectID {
		return false
	}
	if gap := row.Entry.OccurredAt.Sub(last.Entry.OccurredAt); gap < 0 || gap > maxHopGap {
		return false
	}
	prevAfter, _ := stringField(last.Entry.After, "status")
	nextBefore, ok := stringField(row.Entry.Before, "status")
	if !ok || prevAfter == "" || prevAfter != nextBefore {
		return false
	}
	return true
}

// stringField reads one string field out of an audit snapshot.
func stringField(raw []byte, key string) (string, bool) { return activity.StringField(raw, key) }

// sentenceFor renders a group as the sentence the task detail page shows:
// who, and what changed, in words rather than field names. The subject is
// always "this", since the whole page it appears on is already about one
// task and naming it again would be noise.
func sentenceFor(lang, actorLabel string, g historyGroup) string {
	return string(sentenceForSubject(lang, actorLabel, "", "this", "", g))
}

// sentenceForSubject is sentenceFor generalised with an explicit name for
// the record acted on, and an optional link for it. The task detail page
// calls it (via sentenceFor) with the subject fixed at "this"; the
// tenant-wide activity feed (activity.go) calls it directly, naming and
// linking the task a row is about, since a feed spanning every task has no
// single implied subject the way one task's own history does. Reusing this
// one switch statement for both, rather than writing a second sentence
// builder for the feed, is what keeps the two views from ever disagreeing
// about how the same kind of event reads.
//
// It returns template.HTML because the subject, and the actor, may each
// carry a real anchor tag: on the tenant-wide feed the actor's name links to
// the same feed narrowed to that actor, which is how a reader follows one
// person's trail. The task detail page passes no actor link, since every row
// there is already about the one task.
//
// It returns template.HTML because subject may carry a real anchor tag.
// Every other dynamic fragment -- the actor label, state names, field
// labels -- is escaped by hand, since returning template.HTML bypasses the
// automatic escaping html/template would otherwise apply to the whole
// string.
func sentenceForSubject(lang, actorLabel, actorHref, subjectText, subjectHref string, g historyGroup) template.HTML {
	esc := template.HTMLEscapeString
	subject := esc(subjectText)
	if subjectText == "this" {
		subject = esc(i18n.C(lang, activity.Context, subjectText))
	}
	if subjectHref != "" {
		subject = `<a href="` + esc(subjectHref) + `" title="` + subject + `">` + subject + `</a>`
	}
	if actorLabel == "" {
		actorLabel = i18n.C(lang, activity.Context, "The system")
		actorHref = ""
	}
	actor := esc(actorLabel)
	if actorHref != "" {
		actor = `<a class="who-link" href="` + esc(actorHref) + `" title="` + actor + `">` + actor + `</a>`
	}
	hops := make([]core.AuditEntry, len(g.Hops))
	for i, h := range g.Hops {
		hops[i] = h.Entry
	}
	sentence := activity.Sentence(lang, actor, subject, subjectText == "this", hops, g.Latest().Changed, esc)
	return template.HTML(sentence) // #nosec G203 -- every dynamic piece is escaped by hand above or by activity.Sentence
}

// The history view used to carry its own relative-time renderer here. It now
// goes through the handler's TimeStyle (bound into the "relativeAt" template
// function in render.go), which is output.TimeStyle.Relative, so there is a
// single implementation of what "a while ago" means across the CLI and the
// web.
