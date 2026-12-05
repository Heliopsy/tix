// SPDX-License-Identifier: AGPL-3.0-or-later

package httpapi_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/heliopsy/tix/internal/wire"
)

// TestRemovingTheFactorCarriesTheCodeInTheBody pins the body DELETE
// /auth/totp reads: the code reaches the service, and a request with no body
// still does, with no code, for an enrolment that was never confirmed.
func TestRemovingTheFactorCarriesTheCodeInTheBody(t *testing.T) {
	f := newFixture(t)
	resp := f.do(http.MethodDelete, wire.RouteTOTP, f.hostA, f.tokenA, map[string]string{"code": "123456"})
	mustStatus(t, resp, http.StatusNoContent)
	_ = resp.Body.Close()
	resp = f.do(http.MethodDelete, wire.RouteTOTP, f.hostA, f.tokenA, nil)
	mustStatus(t, resp, http.StatusNoContent)
	_ = resp.Body.Close()
	if want := []string{"123456", ""}; !slices.Equal(f.svc.totpRemovals, want) {
		t.Fatalf("RemoveTOTP was called with %q, want %q", f.svc.totpRemovals, want)
	}
}
