// SPDX-License-Identifier: AGPL-3.0-or-later

package sql

import (
	"strconv"

	"github.com/heliopsy/tix/internal/core"
)

// CeilingsPredicate is the condition keeping rows whose level column is at or
// below the reader's ceiling in the project the project column names, with
// its arguments. It is empty when the ceilings reach every level. The casts
// let PostgreSQL type the CASE as an integer.
func CeilingsPredicate(levelCol, projectCol string, c *core.LevelCeilings) (string, []any) {
	c = c.Normal()
	if c == nil {
		return "", nil
	}
	ids := c.ProjectIDs()
	if len(ids) == 0 {
		return levelCol + " <= CAST(? AS INTEGER)", []any{c.Default.Rank()}
	}
	cond := levelCol + " <= CASE " + projectCol
	args := make([]any, 0, 2*len(ids)+1)
	for _, id := range ids {
		cond += " WHEN ? THEN CAST(? AS INTEGER)"
		args = append(args, id, c.Projects[id].Rank())
	}
	return cond + " ELSE CAST(? AS INTEGER) END", append(args, c.Default.Rank())
}

// WhereWithinCeilings keeps the rows at or below the reader's ceilings, and
// adds nothing when they reach every level.
func (b *Builder) WhereWithinCeilings(levelCol, projectCol string, c *core.LevelCeilings) *Builder {
	if cond, args := CeilingsPredicate(levelCol, projectCol, c); cond != "" {
		b.Where(cond, args...)
	}
	return b
}

// CeilingRank is how a ceiling is stored: its rank, or -1 when unset.
func CeilingRank(l core.AccessLevel) int {
	if l == "" {
		return -1
	}
	return l.Rank()
}

// CeilingOf reads a stored ceiling back, empty when unset.
func CeilingOf(rank int) core.AccessLevel {
	if rank < 0 {
		return ""
	}
	return core.LevelAt(rank)
}

// LevelRanks are the stored ranks of the levels, as text, for an IN list
// over CAST(access_level AS TEXT), which both engines read alike.
func LevelRanks(levels []core.AccessLevel) []string {
	out := make([]string, len(levels))
	for i, l := range levels {
		out[i] = strconv.Itoa(l.Rank())
	}
	return out
}
