// SPDX-License-Identifier: AGPL-3.0-or-later

package sql

import (
	"strings"

	"github.com/heliopsy/tix/internal/core"
)

// likeEscape is the escape character every text predicate declares, so a value
// holding a percent sign or an underscore filters for that character rather
// than for the wildcard it spells.
const likeEscape = `\`

// ApplyTextTerms folds explicit title and body predicates into a statement.
//
// It lives here, shared by both engines, on purpose. core.TaskFilter.Query is
// answered natively by each engine -- a tsquery on PostgreSQL, a LIKE on
// SQLite -- and so already means two different things depending on where the
// data sits. These terms are the opposite bargain: the same folded LIKE SQL on
// both, so a weak match selects the same tasks whichever engine answers it.
// Case is folded by Builder.Fold, which on SQLite is a Unicode fold rather
// than the builtin LOWER, so Cyrillic or accented text folds as it does on
// PostgreSQL and in query.Matches.
func ApplyTextTerms(b *Builder, terms []core.TextTerm, titleCol, bodyCol string) error {
	for _, term := range terms {
		if err := term.Validate(); err != nil {
			return err
		}
		cond, args := textPredicate(b, term, titleCol, bodyCol)
		if term.Negate {
			cond = "NOT (" + cond + ")"
		}
		b.Where(cond, args...)
	}
	return nil
}

// textPredicate renders one term over the columns it addresses.
func textPredicate(b *Builder, term core.TextTerm, titleCol, bodyCol string) (string, []any) {
	cols := []string{titleCol}
	switch term.Field {
	case core.TextBody:
		cols = []string{bodyCol}
	case core.TextAny:
		cols = []string{titleCol, bodyCol}
	case core.TextTitle:
	}
	parts := make([]string, 0, len(cols))
	args := make([]any, 0, len(cols))
	for _, col := range cols {
		if term.Mode == core.MatchContains {
			parts = append(parts, b.FoldedLike(col))
			args = append(args, ContainsPattern(term.Value))
			continue
		}
		parts = append(parts, b.Fold(col)+" = "+b.Fold("?"))
		args = append(args, term.Value)
	}
	return "(" + strings.Join(parts, " OR ") + ")", args
}

// LikeEscape is the ESCAPE clause a LIKE predicate built from ContainsPattern
// must carry, so the escape character is declared where the pattern is used.
const LikeEscape = " ESCAPE '" + likeEscape + "'"

// ContainsPattern renders v as a LIKE pattern matching it as a literal
// substring. The predicate it is bound to must carry LikeEscape.
func ContainsPattern(v string) string { return "%" + escapeLike(v) + "%" }

// ApplyContains narrows a statement to the rows where any of cols holds
// value, case-insensitively, folding case the way ApplyTextTerms does. cols
// are column expressions rather than names, so an engine storing one of them
// as a type the fold does not accept passes the cast it needs.
//
// It builds its pattern with ContainsPattern rather than by hand, so the
// package has one spelling of "match this as literal text" and an escaping
// fix cannot reach one caller and miss another.
func ApplyContains(b *Builder, value string, cols ...string) {
	if value == "" || len(cols) == 0 {
		return
	}
	parts := make([]string, 0, len(cols))
	args := make([]any, 0, len(cols))
	for _, col := range cols {
		parts = append(parts, b.FoldedLike(col))
		args = append(args, ContainsPattern(value))
	}
	b.Where("("+strings.Join(parts, " OR ")+")", args...)
}

// FoldFunction is the SQL function the SQLite store registers to fold case
// beyond ASCII. It is not named lower, so the builtin that any index
// expression may use keeps its meaning.
const FoldFunction = "tix_fold"

// Fold wraps expr in the engine's case fold: LOWER on PostgreSQL, which folds
// by locale, and FoldFunction on SQLite, whose LOWER folds ASCII alone.
func (b *Builder) Fold(expr string) string {
	if b.dialect == Postgres {
		return "LOWER(" + expr + ")"
	}
	return FoldFunction + "(" + expr + ")"
}

// FoldedLike is a case-insensitive LIKE of col against one ContainsPattern
// argument, carrying LikeEscape.
func (b *Builder) FoldedLike(col string) string {
	return b.Fold(col) + " LIKE " + b.Fold("?") + LikeEscape
}

// escapeLike neutralises the wildcards inside a user-supplied value.
func escapeLike(v string) string {
	r := strings.NewReplacer(
		likeEscape, likeEscape+likeEscape,
		"%", likeEscape+"%",
		"_", likeEscape+"_",
	)
	return r.Replace(v)
}

// ApplyChecklist narrows a statement by the checklist markers col holds: has
// selects on any marker, open on an unticked one. Both engines answer it with
// the same literal LIKE patterns, which is what query.Matches mirrors.
func ApplyChecklist(b *Builder, col string, has, open core.TriState) {
	all := append(append([]string{}, core.ChecklistOpenMarkers...), core.ChecklistDoneMarkers...)
	applyMarkers(b, col, all, has)
	applyMarkers(b, col, core.ChecklistOpenMarkers, open)
}

func applyMarkers(b *Builder, col string, markers []string, want core.TriState) {
	if want == core.Either {
		return
	}
	terms := make([]string, len(markers))
	args := make([]any, len(markers))
	for i, m := range markers {
		terms[i] = col + " LIKE ?" + LikeEscape
		args[i] = ContainsPattern(m)
	}
	cond := "(" + strings.Join(terms, " OR ") + ")"
	if want == core.No {
		cond = "NOT " + cond
	}
	b.Where(cond, args...)
}

// TaskColumns is cols, the engine's task columns, with tasks.body read as
// empty text when omitBody is set.
func TaskColumns(cols []string, omitBody bool) []string {
	if !omitBody {
		return cols
	}
	out := make([]string, len(cols))
	for i, c := range cols {
		if c == "tasks.body" {
			c = "'' AS body"
		}
		out[i] = c
	}
	return out
}
