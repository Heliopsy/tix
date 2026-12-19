// SPDX-License-Identifier: AGPL-3.0-or-later

package activity

import (
	"encoding/json"
	"sort"
	"strings"

	"github.com/heliopsy/tix/internal/core"
)

// noisyFields change on every mutation and name nothing a reader would act
// on, so they never appear in a sentence or its field summary.
var noisyFields = map[string]bool{
	"updated_at":   true,
	"version":      true,
	"completed_at": true, // implied by a move into a terminal state
}

// fieldLabels names the task fields a sentence may mention. A field missing
// here falls back to its raw key with underscores turned to spaces.
var fieldLabels = map[string]string{
	"title":             "the title",
	"body":              "the description",
	"priority":          "the priority",
	"assignee_actor_id": "the assignee",
	"tags":              "the tags",
	"due_at":            "the due date",
	"recurrence":        "the repeat rule",
	"custom_fields":     "a custom field",
	"depends_on":        "a dependency",
	"blocked":           "the blocked state",
}

// FieldLabel names one changed field for a sentence in lang.
func FieldLabel(lang, key string) string {
	if label, ok := fieldLabels[key]; ok {
		return word(lang, label)
	}
	return strings.ReplaceAll(key, "_", " ")
}

// MeaningfulFields drops the noisy bookkeeping fields from a changed-field
// list, preserving order.
func MeaningfulFields(fields []string) []string {
	out := make([]string, 0, len(fields))
	for _, f := range fields {
		if !noisyFields[f] {
			out = append(out, f)
		}
	}
	return out
}

// Verb reduces an action or event type to the kind of change it records:
// create, delete, update, expire or other.
func Verb(action string) string {
	_, verb, found := strings.Cut(action, ".")
	if !found {
		verb = action
	}
	switch {
	case strings.HasPrefix(verb, "creat"), strings.HasPrefix(verb, "add"),
		strings.HasPrefix(verb, "restor"), strings.HasPrefix(verb, "import"):
		return "create"
	case strings.HasPrefix(verb, "delet"), strings.HasPrefix(verb, "remov"),
		strings.HasPrefix(verb, "revok"), strings.HasPrefix(verb, "prun"),
		strings.HasPrefix(verb, "archiv"):
		return "delete"
	case strings.HasPrefix(verb, "updat"), strings.HasPrefix(verb, "edit"),
		strings.HasPrefix(verb, "transition"), strings.HasPrefix(verb, "put"),
		strings.HasPrefix(verb, "mov"):
		return "update"
	// A lease running out is the one entry nobody performed, and the only one
	// that records work being dropped rather than done.
	case strings.HasPrefix(verb, "expir"), strings.HasPrefix(verb, "lease_expir"):
		return "expire"
	default:
		return "other"
	}
}

// ChangedFields lists, sorted, the snapshot fields an entry changed.
func ChangedFields(entry core.AuditEntry) []string {
	before, after := DecodeSnapshot(entry.Before), DecodeSnapshot(entry.After)
	seen := map[string]bool{}
	for key, value := range after {
		if !equalJSON(before[key], value) {
			seen[key] = true
		}
	}
	for key := range before {
		if _, ok := after[key]; !ok {
			seen[key] = true
		}
	}
	out := make([]string, 0, len(seen))
	for key := range seen {
		out = append(out, key)
	}
	sort.Strings(out)
	return out
}

// DecodeSnapshot reads an audit snapshot into a map, tolerating any shape.
func DecodeSnapshot(raw json.RawMessage) map[string]any {
	if len(raw) == 0 {
		return map[string]any{}
	}
	out := map[string]any{}
	if err := json.Unmarshal(raw, &out); err != nil {
		return map[string]any{}
	}
	return out
}

// equalJSON compares two decoded values by their encoded form.
func equalJSON(a, b any) bool {
	left, errLeft := json.Marshal(a)
	right, errRight := json.Marshal(b)
	if errLeft != nil || errRight != nil {
		return false
	}
	return string(left) == string(right)
}

// StringField reads one string field out of an audit snapshot.
func StringField(raw []byte, key string) (string, bool) {
	v, ok := DecodeSnapshot(raw)[key]
	if !ok {
		return "", false
	}
	s, ok := v.(string)
	return s, ok
}

// Sentence words one change in lang: hops are the entries of one action,
// oldest first, and changed the fields the last one changed. actor and
// subject are already rendered, as plain words or as markup with links; esc
// renders every other dynamic piece the same way. subjectIsThis is true on a
// page that is already about the subject, where an update does not name it
// again.
func Sentence(lang, actor, subject string, subjectIsThis bool, hops []core.AuditEntry, changed []string, esc func(string) string) string {
	first, last := hops[0], hops[len(hops)-1]
	if first.Action == "task.transition" {
		from, _ := StringField(first.Before, "status")
		to, _ := StringField(last.After, "status")
		if len(hops) > 1 {
			return say(lang, "%s moved %s from %s to %s (%d steps)", actor, subject, esc(from), esc(to), len(hops))
		}
		return say(lang, "%s moved %s from %s to %s", actor, subject, esc(from), esc(to))
	}
	if shape, ok := sentenceOf[last.Action]; ok {
		if last.Action == "task.lease_expire" {
			return say(lang, shape, subject)
		}
		if last.Action == "user.login" || last.Action == "user.logout" {
			return say(lang, shape, actor)
		}
		return say(lang, shape, actor, subject)
	}
	if last.Action == "task.update" {
		fields := MeaningfulFields(changed)
		if len(fields) == 0 {
			return say(lang, "%s updated %s", actor, subject)
		}
		labels := make([]string, 0, len(fields))
		for _, f := range fields {
			labels = append(labels, esc(FieldLabel(lang, f)))
		}
		if subjectIsThis {
			return say(lang, "%s updated %s", actor, strings.Join(labels, ", "))
		}
		return say(lang, "%s updated %s on %s", actor, strings.Join(labels, ", "), subject)
	}
	switch Verb(last.Action) {
	case "create":
		return say(lang, "%s created %s", actor, subject)
	case "delete":
		return say(lang, "%s deleted %s", actor, subject)
	default:
		return say(lang, "%s changed %s", actor, subject)
	}
}

// sentenceOf are the actions a sentence has its own words for, beside a
// move and an update, which say more than who and what.
var sentenceOf = map[string]string{
	"task.create":       "%s created %s",
	"task.delete":       "%s deleted %s",
	"task.restore":      "%s restored %s",
	"task.claim":        "%s claimed %s",
	"task.release":      "%s released the claim on %s",
	"task.lease_renew":  "%s renewed the claim on %s",
	"task.reclaim":      "%s reclaimed the lease on %s",
	"task.lease_expire": "The claim on %s expired",
	"user.login":        "%s signed in",
	"user.logout":       "%s signed out",
	"member.add":        "%s added %s to the tenant",
	"member.remove":     "%s removed %s from the tenant",
}
