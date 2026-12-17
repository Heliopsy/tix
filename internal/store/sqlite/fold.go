// SPDX-License-Identifier: AGPL-3.0-or-later

package sqlite

import (
	"database/sql/driver"
	"strings"

	msqlite "modernc.org/sqlite"

	sqlb "github.com/heliopsy/tix/internal/store/sql"
)

// The driver hands a registered function to every connection it opens after
// registration, so registering at package init reaches every store Open makes.
func init() {
	msqlite.MustRegisterDeterministicScalarFunction(sqlb.FoldFunction, 1, fold)
}

// fold lowers text by Unicode rules, as strings.ToLower and so query.Matches
// do, where SQLite's builtin LOWER folds ASCII alone. NULL stays NULL and a
// number is returned unchanged, since LIKE reads it as its text either way.
func fold(_ *msqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
	switch v := args[0].(type) {
	case string:
		return strings.ToLower(v), nil
	case []byte:
		return strings.ToLower(string(v)), nil
	default:
		return v, nil
	}
}
