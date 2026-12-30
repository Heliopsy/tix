// SPDX-License-Identifier: AGPL-3.0-or-later

package web

import "github.com/heliopsy/tix/internal/core"

// The visibility mode names reach the page through t (print "visibility " .),
// which the template walk cannot read as a literal.
func init() {
	labelSets = append(labelSets, func() []string {
		out := make([]string, 0, len(core.VisibilityModes))
		for _, m := range core.VisibilityModes {
			out = append(out, "visibility "+string(m))
		}
		return out
	})
}
