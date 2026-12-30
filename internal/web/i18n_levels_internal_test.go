// SPDX-License-Identifier: AGPL-3.0-or-later

package web

import "github.com/heliopsy/tix/internal/core"

// The level names reach the page through t (print .), which the template
// walk cannot read as a literal.
func init() {
	labelSets = append(labelSets, func() []string {
		out := make([]string, 0, len(core.AccessLevels))
		for _, l := range core.AccessLevels {
			out = append(out, string(l))
		}
		return out
	})
}
