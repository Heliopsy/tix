// SPDX-License-Identifier: AGPL-3.0-or-later

package sql

import (
	"strings"
	"testing"
	"time"

	"github.com/heliopsy/tix/internal/core"
)

func auditQuery(t *testing.T, f core.AuditFilter) (string, []any) {
	t.Helper()
	b, err := New(SQLite, scope, "audit_entries")
	if err != nil {
		t.Fatal(err)
	}
	ApplyAuditFilter(b, f, func(t time.Time) any { return t.UTC().Format(time.RFC3339) }, AuditTextColumns)
	return b.SelectQuery()
}

// Every part of a filter reaches the statement, the exclusions as negations
// and the expression's And as a further conjunction.
func TestApplyAuditFilterRendersEveryPart(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	q, args := auditQuery(t, core.AuditFilter{
		SubjectType: "task", SubjectTypes: []string{"comment"}, SubjectID: "s1", ActorIDs: []string{"a1"},
		Actions: []string{"task.update", "task.*"}, Sources: []core.Source{core.SourceCLI},
		ProjectIDs: []string{"p1"}, TaskIDs: []string{"t9"}, HiddenProjectIDs: []string{"p2"},
		Since: &at, Until: &at, Text: "cert",
		Words: []core.AuditWord{{Text: "raj", ActorIDs: []string{"a2"}, TaskIDs: []string{"t3"}}},
		Exclude: core.AuditExclusion{
			ActorIDs: []string{"a3"}, SubjectTypes: []string{"webhook"}, Actions: []string{"user.*"},
			Sources: []core.Source{core.SourceWeb}, Vias: []core.ViaKind{core.ViaSSH}, Tokens: []string{"ci"},
			ProjectIDs: []string{"p4"}, TaskIDs: []string{"t4"}, Words: []core.AuditWord{{Text: "noise"}},
		},
		And: &core.AuditFilter{SubjectTypes: []string{"artifact"}},
	})
	for _, want := range []string{
		"subject_type = ?", "subject_type IN (?)", "subject_id = ?", "actor_id IN (?)",
		"(action IN (?) OR action LIKE ?", "source IN (?)", "project_id IN (?)", "task_id IN (?)",
		"occurred_at >= ?", "occurred_at <= ?", "COALESCE(actor_id, '') IN (?)", "COALESCE(task_id, '') IN (?)",
		"NOT (action LIKE ?", "NOT (", "via_kind", "via_token",
	} {
		if !strings.Contains(q, want) {
			t.Errorf("the statement lacks %q:\n%s", want, q)
		}
	}
	if strings.Count(q, "subject_type IN (?)") != 2 {
		t.Errorf("the And filter is not applied as a second conjunction:\n%s", q)
	}
	for _, want := range []any{"task.update", "task.%", "user.%", "a2", "t3", "a3", "p4", "t4", "artifact"} {
		found := false
		for _, a := range args {
			if a == want {
				found = true
			}
		}
		if !found {
			t.Errorf("no argument binds %v: %v", want, args)
		}
	}
}

func TestActionPatternsEscapeTheirPrefix(t *testing.T) {
	t.Parallel()
	cond, args := actionPredicate([]string{"task_x.*"})
	if cond != "(action LIKE ?"+LikeEscape+")" || len(args) != 1 || args[0] == "task_x.%" {
		t.Errorf("a prefix pattern renders %s %v; its underscore must be escaped", cond, args)
	}
}

func TestAuditValuesTakesOnlyItsTwoColumns(t *testing.T) {
	t.Parallel()
	b, err := New(SQLite, scope, "audit_entries")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := AuditValues(b, "before_state", nil, nil, nil, nil, 10); err == nil {
		t.Error("AuditValues accepted a column it does not list")
	}
	b, _ = New(SQLite, scope, "audit_entries")
	v, err := AuditValues(b, "via_token", []string{"p1"}, nil, nil, nil, 10)
	if err != nil {
		t.Fatal(err)
	}
	q, _ := v.SelectQuery()
	for _, want := range []string{"SELECT DISTINCT via_token", "via_token <> ''", "project_id", "LIMIT"} {
		if !strings.Contains(q, want) {
			t.Errorf("the values statement lacks %q:\n%s", want, q)
		}
	}
}
