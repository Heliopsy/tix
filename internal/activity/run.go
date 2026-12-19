// SPDX-License-Identifier: AGPL-3.0-or-later

package activity

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/i18n"
	"github.com/heliopsy/tix/internal/output"
)

// A run is entries one actor made back to back that a reader takes in as one
// stretch of work: twenty-five API tokens made in a row, or a task's fields
// and comments worked through together. A feed folds a run into one row that
// counts it, with the entries behind it a toggle away, so one busy minute
// does not push everything else off the page.

// SameRun reports whether b continues the run a is in. Both must be by the
// same actor, and either about the same task, whatever was done to it, or
// about no task and the same action on the same kind of record. Where a run
// may break further, at a day's heading for one, is the caller's to say.
func (p *Page) SameRun(a, b core.AuditEntry) bool {
	if a.ActorID != b.ActorID {
		return false
	}
	ta, tb := p.entryTask(a), p.entryTask(b)
	if ta != nil || tb != nil {
		return ta != nil && tb != nil && ta.ID == tb.ID
	}
	return a.Action == b.Action && a.SubjectType == b.SubjectType
}

// Runs splits entries, in the order a listing holds them, into runs: the
// stretches SameRun joins back to back without crossing a calendar day in
// loc. Each run is a subslice of entries, in the same order.
func (p *Page) Runs(entries []core.AuditEntry, loc *time.Location) [][]core.AuditEntry {
	var out [][]core.AuditEntry
	start := 0
	for i := 1; i <= len(entries); i++ {
		if i < len(entries) && sameDay(entries[i-1].OccurredAt, entries[i].OccurredAt, loc) &&
			p.SameRun(entries[i-1], entries[i]) {
			continue
		}
		out = append(out, entries[start:i])
		start = i
	}
	return out
}

// sameDay reports whether two instants fall on one calendar day in loc.
func sameDay(a, b time.Time, loc *time.Location) bool {
	ya, ma, da := a.In(loc).Date()
	yb, mb, db := b.In(loc).Date()
	return ya == yb && ma == mb && da == db
}

// Fold sets Display.Run on every entry of each run of two or more (Runs),
// worded the way the web Activity screen words a folded row. Entries without
// a Display are left alone.
func (p *Page) Fold(entries []core.AuditEntry, loc *time.Location) {
	for _, run := range p.Runs(entries, loc) {
		if len(run) < 2 {
			continue
		}
		oldest := slices.Clone(run)
		slices.SortFunc(oldest, func(a, b core.AuditEntry) int { return cmp.Compare(a.Seq, b.Seq) })
		actor := p.ActorLabel(oldest[0].ActorID)
		if actor == "" {
			actor = word(p.lang, "The system")
		}
		label := func(s Subject) string { return s.Label }
		r := core.AuditRun{Count: len(run), FirstSeq: oldest[0].Seq, LastSeq: oldest[len(oldest)-1].Seq,
			Summary: p.RunSentence(actor, label, oldest, plain)}
		for i := range run {
			if run[i].Display != nil {
				d := *run[i].Display
				d.Run = &r
				run[i].Display = &d
			}
		}
	}
}

// runPhrase is how a run's sentence words one action: with the record named,
// for the first thing it says, and without, for each after.
type runPhrase struct{ lead, bare string }

// taskPhrases word what may happen to a task and what hangs off it. An
// action missing here is worded from its Verb.
var taskPhrases = map[string]runPhrase{
	"task.create":       {"created %s", "created it"},
	"task.update":       {"updated %s", "updated it"},
	"task.transition":   {"moved %s", "moved it"},
	"task.delete":       {"deleted %s", "deleted it"},
	"task.restore":      {"restored %s", "restored it"},
	"task.claim":        {"claimed %s", "claimed it"},
	"task.release":      {"released the claim on %s", "released the claim"},
	"task.lease_renew":  {"renewed the claim on %s", "renewed the claim"},
	"task.reclaim":      {"reclaimed the lease on %s", "reclaimed the lease"},
	"task.lease_expire": {"let the claim on %s expire", "let the claim expire"},
}

// extraPhrases word what a run may do beside the task's own actions: a
// comment or an artifact on it, or an action with no words of its own,
// worded from its Verb.
var extraPhrases = map[string]runPhrase{
	"comment.create":  {"commented on %s", "commented"},
	"comment.delete":  {"deleted a comment on %s", "deleted a comment"},
	"comment.update":  {"edited a comment on %s", "edited a comment"},
	"artifact.delete": {"removed an artifact from %s", "removed an artifact"},
	"artifact.create": {"added an artifact to %s", "added an artifact"},
	"create":          {"created %s", "created it"},
	"delete":          {"deleted %s", "deleted it"},
	"update":          {"updated %s", "updated it"},
	"other":           {"changed %s", "changed it"},
}

// phraseOf words one entry for a run's sentence.
func phraseOf(e core.AuditEntry) runPhrase {
	if ph, ok := taskPhrases[e.Action]; ok {
		return ph
	}
	verb := Verb(e.Action)
	switch e.SubjectType {
	case "comment":
		if verb != "create" && verb != "delete" {
			verb = "update"
		}
		return extraPhrases["comment."+verb]
	case "artifact":
		if verb != "delete" {
			verb = "create"
		}
		return extraPhrases["artifact."+verb]
	}
	return pastPhrase(e.Action)
}

// pastPhrase is the plain verb a sentence uses for an action it has no words
// of its own for.
func pastPhrase(action string) runPhrase {
	if ph, ok := extraPhrases[Verb(action)]; ok {
		return ph
	}
	return extraPhrases["other"]
}

// Times says how often in lang: once, twice, 3 times.
func Times(lang string, n int) string {
	switch n {
	case 1:
		return word(lang, "once")
	case 2:
		return word(lang, "twice")
	}
	return say(lang, "%d times", n)
}

// RunSentence words a run, oldest entry first, as one sentence in the page's
// language: "nadia updated INFRA-5 6 times and commented 6 times", "nadia
// created 25 API tokens". actor is already rendered; subject renders a
// record the way the caller links one; esc renders every other dynamic
// piece.
func (p *Page) RunSentence(actor string, subject func(Subject) string, run []core.AuditEntry, esc func(string) string) string {
	first := run[0]
	if task := p.entryTask(first); task != nil && task.Ref != "" {
		ref := output.ShowRef(task.Ref)
		named := subject(Subject{Label: ref, Ref: ref, Link: RouteTasks + "/" + task.Ref, ProjectID: task.ProjectID})
		return actor + " " + p.countedPhrases(run, named)
	}
	switch first.Action {
	case "user.login":
		return say(p.lang, "%s signed in %s", actor, Times(p.lang, len(run)))
	case "user.logout":
		return say(p.lang, "%s signed out %s", actor, Times(p.lang, len(run)))
	}
	same := true
	for _, e := range run[1:] {
		same = same && e.SubjectID == first.SubjectID
	}
	lead := pastPhrase(first.Action).lead
	if same {
		return actor + " " + say(p.lang, lead, subject(p.Subject(first))) + " " + Times(p.lang, len(run))
	}
	return actor + " " + say(p.lang, lead, strconv.Itoa(len(run))+" "+esc(p.plural(first.SubjectType)))
}

// countedPhrases words each kind of thing a run did to one task with how
// often, in the order it was first done, the task named in the first. A
// thing done once goes uncounted: "created INFRA-5 and updated it twice".
func (p *Page) countedPhrases(run []core.AuditEntry, named string) string {
	var order []runPhrase
	counts := map[runPhrase]int{}
	for _, e := range run {
		ph := phraseOf(e)
		if counts[ph] == 0 {
			order = append(order, ph)
		}
		counts[ph]++
	}
	parts := make([]string, len(order))
	for i, ph := range order {
		parts[i], _ = i18n.Lookup(p.lang, ph.bare)
		if i == 0 {
			parts[i] = say(p.lang, ph.lead, named)
		}
		if counts[ph] > 1 {
			parts[i] += " " + Times(p.lang, counts[ph])
		}
	}
	if len(parts) == 1 {
		return parts[0]
	}
	return say(p.lang, "%s and %s", strings.Join(parts[:len(parts)-1], ", "), parts[len(parts)-1])
}

// plural names records of a kind in the middle of a sentence: "API tokens",
// "sync sources".
func (p *Page) plural(subjectType string) string {
	kind, ok := core.AuditKindOf(subjectType)
	if !ok {
		return word(p.lang, "records")
	}
	return word(p.lang, englishPlural(kind.Label))
}

// Worded reports whether a sentence (Sentence) already says what an action
// did in its own words, so a row need not also name the action. An action
// the sentence can only call a change is not.
func Worded(action string) bool {
	switch action {
	case "task.transition", "task.create", "task.delete", "task.restore", "task.claim", "task.release",
		"task.lease_renew", "task.reclaim", "task.lease_expire", "task.update",
		"user.login", "user.logout", "member.add", "member.remove":
		return true
	}
	switch Verb(action) {
	case "create", "delete", "update":
		return true
	}
	return false
}
