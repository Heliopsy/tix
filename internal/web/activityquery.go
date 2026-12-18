// SPDX-License-Identifier: AGPL-3.0-or-later

package web

import (
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/query"
)

// activityFilterParam carries the feed's whole filter: the expression `tix
// audit ls --filter` and the API's filter parameter take.
const activityFilterParam = "filter"

// activityLegacyParams are the parameters the feed read before the whole
// filter became one expression. A link that still carries them opens the same
// rows, folded into the expression in this order.
var activityLegacyParams = []string{"q", "actor", "kind", "source", "via", "token", "action", "from", "to"}

// activityQuery is the filter the feed is showing: one expression, read from
// the URL so the address bar addresses the screen's state and a filtered feed
// can be bookmarked, shared and reloaded.
type activityQuery struct {
	Filter string
	// Legacy says the request named the filter in the old parameters, so
	// the address it came in on is not the one the screen links to.
	Legacy bool
}

// activityQueryFrom reads the filter out of a request: filter= as it is,
// followed by every old parameter as the term it means. From and To are
// read in loc, the reader's zone, and become since: and until: instants.
func activityQueryFrom(r *http.Request, loc *time.Location) (activityQuery, error) {
	in := r.URL.Query()
	q := activityQuery{Filter: strings.TrimSpace(in.Get(activityFilterParam))}
	var terms []string
	for _, name := range activityLegacyParams {
		value := strings.TrimSpace(in.Get(name))
		if value == "" {
			continue
		}
		q.Legacy = true
		switch name {
		case "q":
			terms = append(terms, activityWords(value))
		case "from", "to":
		default:
			terms = append(terms, query.Quote(name, value))
		}
	}
	since, until, err := activityWindow(in.Get("from"), in.Get("to"), loc)
	if err != nil {
		return q, err
	}
	if since != "" {
		terms = append(terms, "since:"+since)
	}
	if until != "" {
		terms = append(terms, "until:"+until)
	}
	for _, t := range terms {
		q = q.with(t)
	}
	return q, nil
}

// activityWords is a free-text value as the expression writes it: a bare word
// when it is one, a quoted phrase when it would otherwise read as a key, a
// negation or several words.
func activityWords(value string) string {
	if strings.ContainsAny(value, ` ":~`) || strings.HasPrefix(value, query.NegationPrefix) {
		return `"` + strings.ReplaceAll(value, `"`, "") + `"`
	}
	return value
}

// activityTimeLayouts are the forms a From or To value may take: what a
// datetime-local input posts, and a bare date for a typed address.
var activityTimeLayouts = []string{SnoozeAtLayout, time.DateOnly}

// activityWindow reads From and To as instants in loc and writes them as the
// since and until values the expression takes. To is inclusive: a minute or a
// day names everything up to its own end, so "to 2026-11-12" keeps that whole
// day.
func activityWindow(from, to string, loc *time.Location) (since, until string, err error) {
	from, to = strings.TrimSpace(from), strings.TrimSpace(to)
	var start, end time.Time
	if from != "" {
		t, _, ok := activityInstant(from, loc)
		if !ok {
			return "", "", core.Invalid("from %q is not a date and time", from)
		}
		start, since = t, t.Format(time.RFC3339)
	}
	if to != "" {
		t, span, ok := activityInstant(to, loc)
		if !ok {
			return "", "", core.Invalid("to %q is not a date and time", to)
		}
		end = t.Add(span - time.Nanosecond)
		until = end.Format(time.RFC3339Nano)
	}
	if since != "" && until != "" && end.Before(start) {
		return "", "", core.Invalid("the time window ends before it starts")
	}
	return since, until, nil
}

// activityInstant parses one window bound and reports how long a stretch it
// names: a minute for a date and time, a day for a date.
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

// Active reports whether anything is being filtered out.
func (q activityQuery) Active() bool { return q.Filter != "" }

// terms are the expression's words, each with the key it names.
func (q activityQuery) terms() []query.Term { return activityTerms(q.Filter) }

// activityTerms splits an expression the way the activity grammar reads it.
// The task grammar's spellings that mean something else here are undone: a
// bare @handle is a word, and type: is action:.
func activityTerms(expr string) []query.Term {
	terms := query.Terms(expr)
	for i, t := range terms {
		switch {
		case t.Key == "assignee" && !strings.Contains(t.Raw, ":"):
			terms[i].Key, terms[i].Value = "", strings.TrimPrefix(t.Raw, query.NegationPrefix)
		case t.Key == "type":
			terms[i].Key = "action"
		case t.Key == "text":
			terms[i].Key = ""
		}
	}
	return terms
}

// sameTerm reports whether two terms select by the same key and value,
// whichever way round each is negated.
func sameTerm(a, b query.Term) bool {
	if a.Key != b.Key {
		return false
	}
	if a.Key == "since" || a.Key == "until" {
		return true
	}
	return strings.EqualFold(termValue(a), termValue(b))
}

// termValue is a term's value as two spellings of one choice share it.
func termValue(t query.Term) string {
	v := strings.Trim(t.Value, `"`)
	if t.Key == "actor" {
		v = strings.TrimPrefix(v, "@")
	}
	return v
}

// with is the filter with one more term. A term selecting the same thing is
// replaced rather than kept beside it, so adding -kind:task takes kind:task
// out, and a second since: moves the bound instead of stacking one.
func (q activityQuery) with(raw string) activityQuery {
	added := activityTerms(raw)
	if len(added) == 0 {
		return q
	}
	terms := slices.DeleteFunc(q.terms(), func(t query.Term) bool { return sameTerm(t, added[0]) })
	q.Filter = query.Join(append(terms, query.Term{Raw: raw}))
	return q
}

// without is the filter less every term keep refuses.
func (q activityQuery) without(drop func(query.Term) bool) activityQuery {
	q.Filter = query.Join(slices.DeleteFunc(q.terms(), drop))
	return q
}

// has reports whether the filter holds raw exactly as a selection, negated or
// not as raw is.
func (q activityQuery) has(raw string) bool {
	want := activityTerms(raw)
	if len(want) == 0 {
		return false
	}
	return slices.ContainsFunc(q.terms(), func(t query.Term) bool { return exactTerm(t, want[0]) })
}

// exactTerm reports whether a is b, negated or not as b is. Unlike
// sameTerm, two bounds of one side are only the same when they name the
// same moment, so since:30d is not the Today preset's since.
func exactTerm(a, b query.Term) bool {
	if a.Negated != b.Negated || !sameTerm(a, b) {
		return false
	}
	return (a.Key != "since" && a.Key != "until") || a.Value == b.Value
}

// toggled is the filter with raw taken out when it is in force, and put in
// when it is not.
func (q activityQuery) toggled(raw string) activityQuery {
	if q.has(raw) {
		want := activityTerms(raw)[0]
		return q.without(func(t query.Term) bool { return exactTerm(t, want) })
	}
	return q.with(raw)
}

// values renders the filter as query parameters.
func (q activityQuery) values() url.Values {
	out := url.Values{}
	if q.Filter != "" {
		out.Set(activityFilterParam, q.Filter)
	}
	return out
}

// Href is this filter as a link to the feed, optionally moved to a cursor.
func (q activityQuery) Href(cursor string) string {
	values := q.values()
	if cursor != "" {
		values.Set(CursorParam, cursor)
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

// actorTerm is the term that selects one actor: by handle where it is known,
// which is what a reader can read back, and by identifier otherwise.
func actorTerm(id, handle string) string {
	if handle != "" {
		return "actor:@" + handle
	}
	return "actor:" + id
}

// WithActor is this filter narrowed to one actor, which is what a row's actor
// name links to.
func (q activityQuery) WithActor(id string) string {
	return q.with(actorTerm(id, "")).Href("")
}

// viaTerms are the terms that select one channel, and the token when the
// entry names one.
func viaTerms(v core.Via) []string {
	v = v.Known()
	out := []string{"via:" + string(v.Kind)}
	if v.TokenName != "" {
		out = append(out, query.Quote("token", v.TokenName))
	}
	return out
}

// WithVia is this filter narrowed to one channel, and to the token when the
// entry names one, which is what a row's channel links to.
func (q activityQuery) WithVia(v core.Via) string {
	for _, t := range viaTerms(v) {
		q = q.with(t)
	}
	return q.Href("")
}

// ProjectActivityHref is the Activity screen narrowed to the project a
// project page shows, empty off one.
func (v tasksView) ProjectActivityHref() string {
	if v.Scope == nil {
		return ""
	}
	return activityQuery{Filter: query.Quote("project", v.Scope.Project.Key)}.Href("")
}
