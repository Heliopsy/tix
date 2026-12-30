// SPDX-License-Identifier: AGPL-3.0-or-later

package sql

import (
	"strings"
	"time"

	"github.com/heliopsy/tix/internal/core"
)

// AuditTextColumns are the audit columns a free-text word is searched in,
// before an engine casts the ones it stores as a type the fold does not take.
var AuditTextColumns = []string{
	"action", "subject_type", "source", "via_kind", "via_token", "before_state", "after_state",
}

// ApplyAuditFilter narrows an audit_entries statement to what f selects, every
// part but the page. timeArg renders an instant the way the engine compares
// occurred_at, and textCols are AuditTextColumns as the engine spells them.
// HiddenProjectIDs is applied here like every other part, so no caller can
// list entries without it.
func ApplyAuditFilter(b *Builder, f core.AuditFilter, timeArg func(time.Time) any, textCols []string) {
	if f.SubjectType != "" {
		b.Where("subject_type = ?", f.SubjectType)
	}
	if len(f.SubjectTypes) > 0 {
		b.WhereIn("subject_type", f.SubjectTypes)
	}
	if f.SubjectID != "" {
		b.Where("subject_id = ?", f.SubjectID)
	}
	if len(f.ActorIDs) > 0 {
		b.WhereIn("actor_id", f.ActorIDs)
	}
	if len(f.Actions) > 0 {
		cond, args := actionPredicate(f.Actions)
		b.Where(cond, args...)
	}
	if len(f.Sources) > 0 {
		b.WhereIn("source", sourceStrings(f.Sources))
	}
	ApplyVia(b, f.Vias, f.Tokens)
	if len(f.ProjectIDs) > 0 {
		b.WhereIn("project_id", f.ProjectIDs)
	}
	if len(f.TaskIDs) > 0 {
		b.WhereIn("task_id", f.TaskIDs)
	}
	b.WhereNotIn("project_id", f.HiddenProjectIDs)
	b.WhereWithinCeilings("access_level", "project_id", f.Ceilings)
	b.WhereInSight("task_id", f.Sight, timeArg, true)
	if f.Since != nil {
		b.Where("occurred_at >= ?", timeArg(*f.Since))
	}
	if f.Until != nil {
		b.Where("occurred_at <= ?", timeArg(*f.Until))
	}
	ApplyContains(b, f.Text, textCols...)
	for _, w := range f.Words {
		cond, args := wordPredicate(b, w, textCols)
		b.Where(cond, args...)
	}
	applyAuditExclusion(b, f.Exclude, textCols)
	if f.And != nil {
		ApplyAuditFilter(b, *f.And, timeArg, textCols)
	}
}

// applyAuditExclusion rejects what the exclusion names. A NULL actor or task
// is kept: a system entry is not one made by an excluded actor.
func applyAuditExclusion(b *Builder, x core.AuditExclusion, textCols []string) {
	b.WhereNotIn("actor_id", x.ActorIDs)
	b.WhereNotIn("subject_type", x.SubjectTypes)
	if len(x.Actions) > 0 {
		cond, args := actionPredicate(x.Actions)
		b.Where("NOT "+cond, args...)
	}
	b.WhereNotIn("source", sourceStrings(x.Sources))
	vias := make([]string, len(x.Vias))
	for i, v := range x.Vias {
		vias[i] = string(v)
	}
	b.WhereNotIn("via_kind", vias)
	b.WhereNotIn("via_token", x.Tokens)
	b.WhereNotIn("project_id", x.ProjectIDs)
	b.WhereNotIn("task_id", x.TaskIDs)
	for _, w := range x.Words {
		cond, args := wordPredicate(b, w, textCols)
		b.Where("NOT "+cond, args...)
	}
}

// actionPredicate selects the actions named exactly and those starting with
// the prefix of a pattern ending in "*".
func actionPredicate(actions []string) (string, []any) {
	var exact []string
	var parts []string
	var args []any
	for _, a := range actions {
		if prefix, ok := strings.CutSuffix(a, "*"); ok {
			parts = append(parts, "action LIKE ?"+LikeEscape)
			args = append(args, escapeLike(prefix)+"%")
			continue
		}
		exact = append(exact, a)
	}
	if len(exact) > 0 {
		marks := strings.TrimSuffix(strings.Repeat("?, ", len(exact)), ", ")
		parts = append([]string{"action IN (" + marks + ")"}, parts...)
		head := make([]any, 0, len(exact)+len(args))
		for _, a := range exact {
			head = append(head, a)
		}
		args = append(head, args...)
	}
	return "(" + strings.Join(parts, " OR ") + ")", args
}

// wordPredicate is true when an entry holds a word: in a text column, by one
// of its actors, or about one of its tasks. Every operand is non-NULL, so the
// negation of the predicate is exactly the entries that do not hold it.
func wordPredicate(b *Builder, w core.AuditWord, textCols []string) (string, []any) {
	parts := make([]string, 0, len(textCols)+2)
	args := make([]any, 0, len(textCols)+len(w.ActorIDs)+len(w.TaskIDs))
	for _, col := range textCols {
		parts = append(parts, b.FoldedLike("COALESCE("+col+", '')"))
		args = append(args, ContainsPattern(w.Text))
	}
	for _, in := range []struct {
		col string
		ids []string
	}{{"actor_id", w.ActorIDs}, {"task_id", w.TaskIDs}} {
		if len(in.ids) == 0 {
			continue
		}
		parts = append(parts, "COALESCE("+in.col+", '') IN ("+strings.TrimSuffix(strings.Repeat("?, ", len(in.ids)), ", ")+")")
		for _, id := range in.ids {
			args = append(args, id)
		}
	}
	return "(" + strings.Join(parts, " OR ") + ")", args
}

// sourceStrings renders surfaces as column values.
func sourceStrings(sources []core.Source) []string {
	out := make([]string, len(sources))
	for i, s := range sources {
		out[i] = string(s)
	}
	return out
}

// AuditValues narrows b, an audit_entries builder, to the distinct non-empty
// values of column, which is actor_id or via_token, outside the hidden
// projects and the reader's ceilings and sight, sorted and capped at limit.
func AuditValues(b *Builder, column string, hiddenProjectIDs []string, ceilings *core.LevelCeilings,
	sight *core.Sight, timeArg func(time.Time) any, limit int,
) (*Builder, error) {
	if column != "actor_id" && column != "via_token" {
		return nil, core.Internal("audit values of column %q", column)
	}
	b.Select("DISTINCT " + column).Where(column + " IS NOT NULL").Where(column + " <> ''")
	b.WhereNotIn("project_id", hiddenProjectIDs)
	b.WhereWithinCeilings("access_level", "project_id", ceilings)
	b.WhereInSight("task_id", sight, timeArg, true)
	return b.OrderBy(column, core.Ascending).Limit(limit), nil
}
