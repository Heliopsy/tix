// SPDX-License-Identifier: AGPL-3.0-or-later

package activity

import (
	"encoding/json"
	"sort"
	"strconv"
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

// FieldLabel names one changed field for a sentence.
func FieldLabel(key string) string {
	if label, ok := fieldLabels[key]; ok {
		return label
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

// Sentence words one change: hops are the entries of one action, oldest
// first, and changed the fields the last one changed. actor and subject are
// already rendered, as plain words or as markup with links; esc renders
// every other dynamic piece the same way. subjectIsThis is true on a page
// that is already about the subject, where an update does not name it again.
func Sentence(actor, subject string, subjectIsThis bool, hops []core.AuditEntry, changed []string, esc func(string) string) string {
	first, last := hops[0], hops[len(hops)-1]
	switch {
	case first.Action == "task.transition":
		from, _ := StringField(first.Before, "status")
		to, _ := StringField(last.After, "status")
		sentence := actor + " moved " + subject + " from " + esc(from) + " to " + esc(to)
		if len(hops) > 1 {
			sentence += " (" + strconv.Itoa(len(hops)) + " steps)"
		}
		return sentence
	case last.Action == "task.create":
		return actor + " created " + subject
	case last.Action == "task.delete":
		return actor + " deleted " + subject
	case last.Action == "task.restore":
		return actor + " restored " + subject
	case last.Action == "task.claim":
		return actor + " claimed " + subject
	case last.Action == "task.release":
		return actor + " released the claim on " + subject
	case last.Action == "task.lease_renew":
		return actor + " renewed the claim on " + subject
	case last.Action == "task.reclaim":
		return actor + " reclaimed the lease on " + subject
	case last.Action == "task.lease_expire":
		return "The claim on " + subject + " expired"
	case last.Action == "user.login":
		return actor + " signed in"
	case last.Action == "user.logout":
		return actor + " signed out"
	case last.Action == "member.add":
		return actor + " added " + subject + " to the tenant"
	case last.Action == "member.remove":
		return actor + " removed " + subject + " from the tenant"
	case last.Action == "task.update":
		fields := MeaningfulFields(changed)
		if len(fields) == 0 {
			return actor + " updated " + subject
		}
		labels := make([]string, 0, len(fields))
		for _, f := range fields {
			labels = append(labels, esc(FieldLabel(f)))
		}
		sentence := actor + " updated " + strings.Join(labels, ", ")
		if !subjectIsThis {
			sentence += " on " + subject
		}
		return sentence
	default:
		switch Verb(last.Action) {
		case "create":
			return actor + " created " + subject
		case "delete":
			return actor + " deleted " + subject
		default:
			return actor + " changed " + subject
		}
	}
}
