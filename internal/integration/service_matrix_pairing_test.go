// SPDX-License-Identifier: AGPL-3.0-or-later

package integration

import (
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

// Pairing the mobile app joins the table here, so both transports issue the
// same pairing, mint the same token from it, and refuse a spent or unknown
// code alike.
func init() {
	serviceScenarios = append(serviceScenarios, svcScenario{
		name:   "a token pairing redeemed once, then refused",
		covers: []string{"CreatePairing", "RedeemPairing"},
		run: func(t *testing.T, tg target, _ *matrixHarness) (sig, error) {
			issued, err := tg.svc.CreatePairing(tg.ctx, core.CreatePairingInput{Name: "matrix-phone",
				Scopes: []core.Scope{core.ScopeTaskRead}})
			if err != nil {
				return nil, err
			}
			got, err := tg.svc.RedeemPairing(tg.ctx, core.RedeemPairingInput{Code: issued.Code})
			mustf(t, tg, err, "redeeming the pairing")
			_, spent := tg.svc.RedeemPairing(tg.ctx, core.RedeemPairingInput{Code: issued.Code})
			_, unknown := tg.svc.RedeemPairing(tg.ctx, core.RedeemPairingInput{Code: strings.Repeat("x", 43)})
			_, empty := tg.svc.RedeemPairing(tg.ctx, core.RedeemPairingInput{})
			return sig{
				"kind":          string(issued.Kind),
				"code_len":      len(issued.Code),
				"ttl":           issued.ExpiresAt.Sub(issued.CreatedAt).String(),
				"token_name":    issued.TokenName,
				"redeemed_kind": string(got.Kind),
				"token_scopes":  scopeList(got.Token.Scopes),
				"same_actor":    got.Token.ActorID == issued.ActorID && got.ActorID == issued.ActorID,
				"has_value":     got.Token.Token != "",
				"claim":         got.Token.RequireClaim,
				"spent":         string(core.KindOf(spent)),
				"unknown":       string(core.KindOf(unknown)),
				"same_answer":   spent != nil && unknown != nil && spent.Error() == unknown.Error(),
				"empty_field":   core.FieldOf(empty),
			}, nil
		},
	})
}

// scopeList renders scopes for a signature.
func scopeList(scopes []core.Scope) string {
	out := make([]string, len(scopes))
	for i, s := range scopes {
		out[i] = string(s)
	}
	return strings.Join(out, ",")
}
