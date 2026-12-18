// SPDX-License-Identifier: AGPL-3.0-or-later

package tui

import (
	"strings"

	"charm.land/bubbles/v2/key"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/output"
	"github.com/heliopsy/tix/internal/query"
)

// activityCompletionCap bounds how many completions the filter bar offers
// for one word, so a tenant with thousands of actors stays responsive.
const activityCompletionCap = 60

// activityCompletionKeys are the keys the filter bar completes, in the order
// it offers them. The aliases type and q are left out: they are the same
// terms as action and text under another name.
var activityCompletionKeys = []string{
	"kind", "action", "actor", "project", "task", "via", "source", "token", "since", "until", "text",
}

// ActivityVocabulary is what the activity filter bar completes values from,
// keyed by the term's key.
type ActivityVocabulary map[string][]string

// activityVocabulary gathers the values each key can take: the kinds,
// actions, channels and surfaces the service records, the actors and tokens
// the reader's log holds, and the projects this session has listed.
func (m Model) activityVocabulary() ActivityVocabulary {
	v := ActivityVocabulary{
		"kind":  core.AuditKindTypes(),
		"since": {"1h", "24h", "7d", "30d"},
		"until": {"1h", "24h", "7d", "30d"},
		"actor": {"me"},
	}
	seenPrefix := map[string]bool{}
	for _, a := range core.AuditActions() {
		if prefix, _, ok := strings.Cut(a.Value, "."); ok && !seenPrefix[prefix] {
			seenPrefix[prefix] = true
			v["action"] = append(v["action"], prefix+".*")
		}
		v["action"] = append(v["action"], a.Value)
	}
	for _, k := range core.ViaKinds {
		v["via"] = append(v["via"], string(k))
	}
	for _, s := range core.AuditSources {
		v["source"] = append(v["source"], string(s))
	}
	for _, p := range m.projects {
		v["project"] = append(v["project"], output.ShowKey(p.Key))
	}
	if m.detail != nil && m.detail.task.Ref != "" {
		v["task"] = append(v["task"], output.ShowRef(m.detail.task.Ref))
	}
	if f := m.actLog.facets; f != nil {
		v["token"] = append(v["token"], f.Tokens...)
		for _, a := range f.Actors {
			if a.Handle != "" {
				v["actor"] = append(v["actor"], "@"+a.Handle)
			}
		}
	}
	return v
}

// ActivityCompletions lists whole filter expressions that complete the last
// word of value: a key while the word has no colon, then the values the
// vocabulary holds for that key. Each starts with value as typed, which is
// what the input's own completion matches on.
func ActivityCompletions(value string, vocab ActivityVocabulary) []string {
	cut := strings.LastIndex(value, " ") + 1
	before, word := value[:cut], value[cut:]
	if strings.Count(before, `"`)%2 == 1 {
		return nil
	}
	sign := ""
	if rest, ok := strings.CutPrefix(word, query.NegationPrefix); ok {
		sign, word = query.NegationPrefix, rest
	}
	typedKey, partial, hasColon := strings.Cut(word, ":")
	var out []string
	if !hasColon {
		for _, k := range activityCompletionKeys {
			if strings.HasPrefix(k, strings.ToLower(word)) {
				out = append(out, before+sign+k+":")
			}
		}
		return out
	}
	values := vocab[canonicalActivityKey(typedKey)]
	for _, val := range values {
		spelled := val
		if strings.HasPrefix(val, "@") && partial != "" && !strings.HasPrefix(partial, "@") {
			spelled = strings.TrimPrefix(val, "@")
		}
		if !strings.HasPrefix(strings.ToLower(spelled), strings.ToLower(partial)) || strings.EqualFold(spelled, partial) {
			continue
		}
		out = append(out, before+sign+query.Quote(typedKey, spelled))
		if len(out) == activityCompletionCap {
			break
		}
	}
	return out
}

// canonicalActivityKey folds the activity grammar's aliases.
func canonicalActivityKey(key string) string {
	switch k := strings.ToLower(strings.TrimSpace(key)); k {
	case "type":
		return "action"
	case "q":
		return "text"
	default:
		return k
	}
}

// startActivityPrompt opens the activity filter bar with completion on.
func (m Model) startActivityPrompt() Model {
	m = m.startPrompt(promptActivityFilter, m.activityFilterText)
	m.input.ShowSuggestions = true
	m.input.SetSuggestions(ActivityCompletions(m.input.Value(), m.activityVocabulary()))
	return m
}

// activityCompletionRow names the completions on offer for the word being
// typed, the one tab would take first, and the keys that move between them.
func (m Model) activityCompletionRow() (string, bool) {
	matched := m.input.MatchedSuggestions()
	if len(matched) == 0 && m.input.Value() == "" {
		matched = ActivityCompletions("", nil)
	}
	if len(matched) == 0 {
		return "", false
	}
	cut := strings.LastIndex(m.input.Value(), " ") + 1
	current := m.input.CurrentSuggestionIndex()
	words := make([]string, 0, len(matched))
	for i, s := range matched {
		word := s
		if cut <= len(s) {
			word = s[cut:]
		}
		if i == current && len(m.input.MatchedSuggestions()) > 0 {
			word = m.theme.Ref.Render(word)
		} else {
			word = m.theme.Dim.Render(word)
		}
		words = append(words, word)
	}
	legend := m.theme.Dim.Render(keyNames(m.input.KeyMap.AcceptSuggestion) + " completes, " +
		keyNames(m.input.KeyMap.NextSuggestion) + " cycles: ")
	return legend + strings.Join(words, "  "), true
}

// keyNames is a binding's keys as a reader types them.
func keyNames(b key.Binding) string { return strings.Join(b.Keys(), "/") }
