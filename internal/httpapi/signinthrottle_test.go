// SPDX-License-Identifier: AGPL-3.0-or-later

package httpapi_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/httpapi"
	"github.com/heliopsy/tix/internal/wire"
)

// Sign-in attempts from one address are throttled: a burst goes through, the
// next is refused with 429 and Retry-After before reaching the service, and the
// allowance comes back with time. Requests that are not sign-in attempts are
// not counted.
func TestSignInAttemptsAreThrottledPerAddress(t *testing.T) {
	for _, path := range []string{wire.RouteSSHVerify, wire.InviteTokenPrefix + "tix_inv_nope", wire.RouteLogin,
		wire.RoutePairRedeem} {
		t.Run(path, func(t *testing.T) {
			f := newFixtureWith(t, func(f *apiFixture, cfg *httpapi.Config) { cfg.Clock = f.clock })
			junk := core.SSHLoginInput{PublicKey: "x", Signature: "x", Nonce: "x"}
			for i := range 20 {
				resp := f.do(http.MethodPost, path, f.hostA, "", junk)
				_ = resp.Body.Close()
				if resp.StatusCode == http.StatusTooManyRequests {
					t.Fatalf("attempt %d was throttled inside the burst", i+1)
				}
			}
			resp := f.do(http.MethodPost, path, f.hostA, "", junk)
			text := bodyText(t, resp)
			if resp.StatusCode != http.StatusTooManyRequests || resp.Header.Get("Retry-After") == "" ||
				!strings.Contains(text, httpapi.ReasonSignInThrottled) {
				t.Fatalf("attempt 21 answered %d %q Retry-After %q, want 429 naming %s",
					resp.StatusCode, text, resp.Header.Get("Retry-After"), httpapi.ReasonSignInThrottled)
			}
			health := f.do(http.MethodGet, wire.RouteHealth, f.hostA, "", nil)
			_ = health.Body.Close()
			if health.StatusCode == http.StatusTooManyRequests {
				t.Fatal("a request that is not a sign-in was throttled")
			}
			f.clock.Advance(time.Minute)
			again := f.do(http.MethodPost, path, f.hostA, "", junk)
			_ = again.Body.Close()
			if again.StatusCode == http.StatusTooManyRequests {
				t.Fatal("the allowance did not come back with time")
			}
		})
	}
}
