// SPDX-License-Identifier: AGPL-3.0-or-later

package query

import (
	"strconv"
	"strings"
	"time"

	"github.com/heliopsy/tix/internal/core"
)

// ActivityKeys are the term prefixes the activity filter accepts. They are
// not the task filter's keys: a task row is always a task, so "kind" and
// "source" have nothing to select there, while an activity row is whatever
// the tenant just did and has no status, priority or due date to ask about.
// The lexer, the negation prefix and the weak operator are shared, so the two
// grammars are spelled the same way even where their vocabularies differ.
var ActivityKeys = []string{
	"actor", "kind", "action", "type", "project", "task", "source", "via", "token", "since", "until", "text", "q",
}

// ActivitySyntaxHint is the one line that tells somebody the operators exist,
// the activity counterpart of SyntaxHint.
func ActivitySyntaxHint() string {
	return "prefix a term with " + NegationPrefix + " to exclude it (" + NegationPrefix +
		"kind:webhook); action:task.* matches a prefix; since:7d and until:2026-01-31 bound the time; " +
		"bare words match anywhere in the row"
}

// ActivitySources are the surfaces a recorded change can have arrived from.
var ActivitySources = core.AuditSources

// ActivityFilter selects rows of the activity feed: the audit log every
// surface reads and the live event tail the terminal interface draws.
// Projects, tasks and actors are as typed, a key, reference or handle as
// often as an identifier; the service resolves them.
type ActivityFilter struct {
	Text     []string
	Actors   []string
	Kinds    []string
	Actions  []string
	Projects []string
	Tasks    []string
	Sources  []core.Source
	Vias     []core.ViaKind
	Tokens   []string
	Since    string
	Until    string
	Exclude  ActivityExclusion
}

// ActivityExclusion holds the terms an activity filter rejects rows for.
type ActivityExclusion struct {
	Text     []string
	Actors   []string
	Kinds    []string
	Actions  []string
	Projects []string
	Tasks    []string
	Sources  []core.Source
	Vias     []core.ViaKind
	Tokens   []string
}

// ActivityRow is one row of the feed reduced to what a filter asks about, so
// that one matcher answers an audit entry and a live event alike rather than
// each surface growing its own. Actors lists every name a row's actor answers
// to, because an event carries a handle where an audit entry carries only the
// identifier, and "actor:me" should find both.
type ActivityRow struct {
	Actors []string
	Kind   string
	Action string
	Source core.Source
	Via    core.ViaKind
	Token  string
	Text   []string
}

// AuditRow reduces an audit entry to the row a filter is answered against.
// The free text is matched against what the entry itself records rather than
// the sentence a screen renders it as, because the snapshots are where the
// words somebody actually searches for live: a task's ref and title, a
// project's key, a comment's body.
func AuditRow(e core.AuditEntry) ActivityRow {
	return ActivityRow{
		Actors: []string{e.ActorID},
		Kind:   e.SubjectType,
		Action: e.Action,
		Source: e.Source,
		Via:    e.Via.Known().Kind,
		Token:  e.Via.TokenName,
		Text: []string{
			e.Action, e.SubjectType, e.SubjectID, string(e.Source),
			string(e.Via.Known().Kind), e.Via.TokenName,
			string(e.Before), string(e.After),
		},
	}
}

// ParseActivity turns an activity filter expression into the filter both the
// audit listing and the live tail are selected by.
func ParseActivity(expr string) (ActivityFilter, error) {
	var f ActivityFilter
	tokens, err := tokenize(expr)
	if err != nil {
		return ActivityFilter{}, err
	}
	for _, tok := range tokens {
		if tok.quoted {
			f.Text = append(f.Text, tok.text)
			continue
		}
		text, negate := strings.CutPrefix(tok.text, NegationPrefix)
		key, value, _, ok := cutTerm(text)
		if !ok {
			if text != "" {
				appendTo(&f.Text, &f.Exclude.Text, text, negate)
			}
			continue
		}
		if err := f.applyActivityTerm(strings.ToLower(strings.TrimSpace(key)), value, negate); err != nil {
			return ActivityFilter{}, err
		}
	}
	return f, nil
}

// applyActivityTerm folds one term into the filter. The weak operator is
// accepted wherever a value is free text and means exactly what ":" means
// here, because every activity text match is already a substring match: a row
// is a rendered record rather than a field somebody typed the whole of.
func (f *ActivityFilter) applyActivityTerm(key, value string, negate bool) error {
	value = strings.TrimSpace(strings.Trim(value, `"`))
	if value == "" {
		return core.Invalid("activity filter term %q has no value", key)
	}
	switch key {
	case "actor":
		appendTo(&f.Actors, &f.Exclude.Actors, value, negate)
	case "kind":
		kind, err := ParseKind(value)
		if err != nil {
			return err
		}
		appendTo(&f.Kinds, &f.Exclude.Kinds, kind, negate)
	case "action", "type":
		appendTo(&f.Actions, &f.Exclude.Actions, strings.ToLower(value), negate)
	case "project":
		appendTo(&f.Projects, &f.Exclude.Projects, value, negate)
	case "task":
		appendTo(&f.Tasks, &f.Exclude.Tasks, value, negate)
	case "source":
		source, err := ParseSource(value)
		if err != nil {
			return err
		}
		if negate {
			f.Exclude.Sources = append(f.Exclude.Sources, source)
			return nil
		}
		f.Sources = append(f.Sources, source)
	case "via":
		via, err := ParseVia(value)
		if err != nil {
			return err
		}
		if negate {
			f.Exclude.Vias = append(f.Exclude.Vias, via)
			return nil
		}
		f.Vias = append(f.Vias, via)
	case "token":
		appendTo(&f.Tokens, &f.Exclude.Tokens, value, negate)
	case "since", "until":
		return f.applyBound(key, value, negate)
	case "text", "q":
		appendTo(&f.Text, &f.Exclude.Text, value, negate)
	default:
		return core.Invalid("unknown activity filter key %q; try one of %s",
			key, strings.Join(ActivityKeys, ", "))
	}
	return nil
}

// applyBound records a since or until term, checking it reads as a time now
// so a typo is refused where it was typed rather than when the listing runs.
func (f *ActivityFilter) applyBound(key, value string, negate bool) error {
	if negate {
		return core.Invalid("%s cannot be negated; use the other bound", key)
	}
	if _, err := ActivityTime(value, time.Time{}, key == "until"); err != nil {
		return err
	}
	if key == "since" {
		f.Since = value
	} else {
		f.Until = value
	}
	return nil
}

// ActivityTime reads a since or until value: an RFC 3339 instant, a date and
// time such as 2026-01-31T09:00 or a date read in UTC, or an age such as 30m,
// 12h, 7d or 2w counted back from now. An until date or minute includes the
// whole of it, so until:2026-01-31 keeps that day.
func ActivityTime(value string, now time.Time, until bool) (time.Time, error) {
	value = strings.TrimSpace(value)
	if t, err := time.Parse(time.RFC3339, value); err == nil {
		return t.UTC(), nil
	}
	for _, unit := range []struct {
		layout string
		span   time.Duration
	}{{"2006-01-02T15:04", time.Minute}, {"2006-01-02 15:04", time.Minute}, {time.DateOnly, 24 * time.Hour}} {
		if t, err := time.Parse(unit.layout, value); err == nil {
			if until {
				t = t.Add(unit.span - time.Nanosecond)
			}
			return t.UTC(), nil
		}
	}
	if age, ok := activityAge(value); ok {
		return now.Add(-age).UTC(), nil
	}
	return time.Time{}, core.Invalid(
		"time %q must be RFC 3339, a date such as 2026-01-31, or an age such as 30m, 12h, 7d or 2w", value)
}

// activityAge reads an age such as 7d: a whole number and one of m, h, d or w.
func activityAge(value string) (time.Duration, bool) {
	if len(value) < 2 {
		return 0, false
	}
	units := map[byte]time.Duration{'m': time.Minute, 'h': time.Hour, 'd': 24 * time.Hour, 'w': 7 * 24 * time.Hour}
	unit, ok := units[value[len(value)-1]]
	if !ok {
		return 0, false
	}
	n, err := strconv.Atoi(value[:len(value)-1])
	if err != nil || n < 0 || n > 100000 {
		return 0, false
	}
	return time.Duration(n) * unit, true
}

// ParseKind resolves a subject kind, naming the alternatives when it cannot,
// for the reason ParseSource refuses an unknown surface.
func ParseKind(value string) (string, error) {
	want := strings.ToLower(strings.TrimSpace(value))
	if _, ok := core.AuditKindOf(want); ok {
		return want, nil
	}
	return "", core.Invalid("unknown kind %q; try one of %s", value, strings.Join(core.AuditKindTypes(), ", "))
}

// ParseSource resolves a surface name, naming the alternatives when it cannot.
// An unknown name is refused rather than passed through, because a filter on a
// source nothing records selects nothing and looks like an empty log.
func ParseSource(value string) (core.Source, error) {
	want := core.Source(strings.ToLower(strings.TrimSpace(value)))
	for _, s := range ActivitySources {
		if s == want {
			return s, nil
		}
	}
	return "", core.Invalid("unknown source %q; try one of %s", value, sourceNames())
}

// ParseVia resolves an access channel name, naming the alternatives when it
// cannot, for the same reason ParseSource refuses an unknown surface.
func ParseVia(value string) (core.ViaKind, error) {
	want := core.ViaKind(strings.ToLower(strings.TrimSpace(value)))
	if want.Valid() {
		return want, nil
	}
	names := make([]string, len(core.ViaKinds))
	for i, k := range core.ViaKinds {
		names[i] = string(k)
	}
	return "", core.Invalid("unknown access channel %q; try one of %s", value, strings.Join(names, ", "))
}

// sourceNames renders the recorded surfaces for a message.
func sourceNames() string {
	out := make([]string, 0, len(ActivitySources))
	for _, s := range ActivitySources {
		out = append(out, string(s))
	}
	return strings.Join(out, ", ")
}

// Active reports whether the filter selects anything out.
func (f ActivityFilter) Active() bool {
	x := f.Exclude
	return len(f.Text) > 0 || len(f.Actors) > 0 || len(f.Kinds) > 0 || len(f.Actions) > 0 ||
		len(f.Projects) > 0 || len(f.Tasks) > 0 || len(f.Sources) > 0 || len(f.Vias) > 0 ||
		len(f.Tokens) > 0 || f.Since != "" || f.Until != "" ||
		len(x.Text) > 0 || len(x.Actors) > 0 || len(x.Kinds) > 0 || len(x.Actions) > 0 ||
		len(x.Projects) > 0 || len(x.Tasks) > 0 || len(x.Sources) > 0 || len(x.Vias) > 0 || len(x.Tokens) > 0
}

// UnsupportedForEvents names the terms the live event tail cannot answer. An
// event carries no source: the outbox records what happened, not which surface
// asked for it, so a source term on the tail would silently select nothing.
// Projects and tasks are named by key and reference, which only the service
// resolves, and a time bound means nothing on a tail that only grows. Saying
// so is the honest answer; the audit log is where these live.
func (f ActivityFilter) UnsupportedForEvents() []string {
	x := f.Exclude
	var out []string
	if len(f.Sources) > 0 || len(x.Sources) > 0 {
		out = append(out, "source")
	}
	if len(f.Projects) > 0 || len(x.Projects) > 0 {
		out = append(out, "project")
	}
	if len(f.Tasks) > 0 || len(x.Tasks) > 0 {
		out = append(out, "task")
	}
	if f.Since != "" || f.Until != "" {
		out = append(out, "since or until")
	}
	return out
}

// Matches reports whether a row satisfies the filter. Values of one key are
// alternatives, keys are conjunctions, and every free-text word must appear
// somewhere in the row.
func (f ActivityFilter) Matches(r ActivityRow) bool {
	switch {
	case !matchesAny(f.Actors, r.Actors...):
		return false
	case !matchesAny(f.Kinds, r.Kind):
		return false
	case len(f.Actions) > 0 && !matchesAction(f.Actions, r.Action):
		return false
	case !matchesAny(sourceStrings(f.Sources), string(r.Source)):
		return false
	case !matchesAny(viaStrings(f.Vias), string(r.Via)):
		return false
	case !matchesAny(f.Tokens, r.Token):
		return false
	case excludes(viaStrings(f.Exclude.Vias), string(r.Via)):
		return false
	case excludes(f.Exclude.Tokens, r.Token):
		return false
	case excludes(f.Exclude.Actors, r.Actors...):
		return false
	case excludes(f.Exclude.Kinds, r.Kind):
		return false
	case matchesAction(f.Exclude.Actions, r.Action):
		return false
	case excludes(sourceStrings(f.Exclude.Sources), string(r.Source)):
		return false
	}
	for _, want := range f.Text {
		if !containsText(r.Text, want) {
			return false
		}
	}
	for _, unwanted := range f.Exclude.Text {
		if containsText(r.Text, unwanted) {
			return false
		}
	}
	return true
}

// matchesAny reports whether any candidate equals one of the wanted values,
// ignoring case. An empty want list selects everything.
func matchesAny(want []string, candidates ...string) bool {
	if len(want) == 0 {
		return true
	}
	for _, w := range want {
		for _, c := range candidates {
			if strings.EqualFold(w, c) {
				return true
			}
		}
	}
	return false
}

// excludes reports whether any candidate is one of the rejected values. An
// empty rejection list excludes nothing, which is the opposite of what an
// empty selection list means, so the two cannot share one helper.
func excludes(unwanted []string, candidates ...string) bool {
	if len(unwanted) == 0 {
		return false
	}
	return matchesAny(unwanted, candidates...)
}

// containsText reports whether any searchable field holds the needle.
func containsText(fields []string, needle string) bool {
	lowered := strings.ToLower(needle)
	for _, field := range fields {
		if strings.Contains(strings.ToLower(field), lowered) {
			return true
		}
	}
	return false
}

// sourceStrings renders sources for the shared comparison.
func sourceStrings(sources []core.Source) []string {
	out := make([]string, 0, len(sources))
	for _, s := range sources {
		out = append(out, string(s))
	}
	return out
}

// viaStrings renders access channels for the shared comparison.
func viaStrings(vias []core.ViaKind) []string {
	out := make([]string, 0, len(vias))
	for _, v := range vias {
		out = append(out, string(v))
	}
	return out
}

// matchesAction reports whether an action is one of the patterns, each
// exact or a prefix ending in "*", ignoring case.
func matchesAction(patterns []string, action string) bool {
	action = strings.ToLower(action)
	for _, p := range patterns {
		if core.AuditActionMatches(strings.ToLower(p), action) {
			return true
		}
	}
	return false
}

// AuditFilter turns the whole filter into an audit query, reading since and
// until against now. Projects, tasks and actors stay as typed for the
// service to resolve, and free text becomes Words with nothing resolved yet.
// A caller combining it with flags of its own puts it in their filter's And,
// so neither widens the other.
func (f ActivityFilter) AuditFilter(now time.Time) (core.AuditFilter, error) {
	out := core.AuditFilter{
		ActorIDs: f.Actors, SubjectTypes: f.Kinds, Actions: f.Actions, ProjectIDs: f.Projects,
		TaskIDs: f.Tasks, Sources: f.Sources, Vias: f.Vias, Tokens: f.Tokens,
		Exclude: core.AuditExclusion{
			ActorIDs: f.Exclude.Actors, SubjectTypes: f.Exclude.Kinds, Actions: f.Exclude.Actions,
			ProjectIDs: f.Exclude.Projects, TaskIDs: f.Exclude.Tasks, Sources: f.Exclude.Sources,
			Vias: f.Exclude.Vias, Tokens: f.Exclude.Tokens,
		},
	}
	for _, w := range f.Text {
		out.Words = append(out.Words, core.AuditWord{Text: w})
	}
	for _, w := range f.Exclude.Text {
		out.Exclude.Words = append(out.Exclude.Words, core.AuditWord{Text: w})
	}
	for _, bound := range []struct {
		value string
		until bool
		into  **time.Time
	}{{f.Since, false, &out.Since}, {f.Until, true, &out.Until}} {
		if bound.value == "" {
			continue
		}
		t, err := ActivityTime(bound.value, now, bound.until)
		if err != nil {
			return core.AuditFilter{}, err
		}
		*bound.into = &t
	}
	return out, nil
}
