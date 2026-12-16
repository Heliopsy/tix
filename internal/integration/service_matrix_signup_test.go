// SPDX-License-Identifier: AGPL-3.0-or-later

package integration

import (
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

// Sign-up joins the table here, so both transports are held to the same
// receipt, the same refusal and the same answer for a taken address.
func init() {
	serviceScenarios = append(serviceScenarios, svcScenario{
		name:   "a sign-up, a taken address and a refused password",
		covers: []string{"SignUp"},
		run: func(t *testing.T, tg target, _ *matrixHarness) (sig, error) {
			options, err := tg.svc.SignInOptions(tg.ctx)
			mustf(t, tg, err, "reading the sign-in options")
			if options.SignUp == nil {
				t.Fatalf("%s: sign-up is not offered", tg.name)
			}
			fresh, err := tg.svc.SignUp(tg.ctx, core.SignUpInput{Email: "Ada@Example.test",
				Password: "correct horse battery", Handle: "ada", DisplayName: "Ada"})
			if err != nil {
				return nil, err
			}
			taken, err := tg.svc.SignUp(tg.ctx, core.SignUpInput{Email: "matrix@example.test",
				Password: "correct horse battery"})
			mustf(t, tg, err, "signing up a taken address")
			_, short := tg.svc.SignUp(tg.ctx, core.SignUpInput{Email: "bea@example.test", Password: "short"})
			return sig{
				"offered_role": string(options.SignUp.Role),
				"email":        fresh.Email,
				"message":      fresh.Message,
				"taken_same":   *taken == core.SignUpReceipt{Email: "matrix@example.test", Message: fresh.Message},
				"short_kind":   string(core.KindOf(short)),
				"short_field":  core.FieldOf(short),
			}, nil
		},
	})
}
