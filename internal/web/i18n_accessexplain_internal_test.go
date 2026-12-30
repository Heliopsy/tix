// SPDX-License-Identifier: AGPL-3.0-or-later

package web

import "github.com/heliopsy/tix/internal/core"

// The verdict and outcome names reach the explanation screen through t
// (print "verdict " .), which the template walk cannot read as a literal.
func init() {
	labelSets = append(labelSets, func() []string {
		out := []string{}
		for _, v := range []core.AccessVerdict{core.AccessAllowed, core.AccessRefused, core.AccessHidden} {
			out = append(out, "verdict "+string(v))
		}
		for _, o := range []core.FactorOutcome{core.FactorAllows, core.FactorPasses, core.FactorRefuses,
			core.FactorNotes, core.FactorOff} {
			out = append(out, "outcome "+string(o))
		}
		return out
	})
}
