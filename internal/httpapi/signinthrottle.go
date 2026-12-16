// SPDX-License-Identifier: AGPL-3.0-or-later

package httpapi

import (
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/ratelimit"
	"github.com/heliopsy/tix/internal/wire"
)

// The sign-in throttle: a burst of attempts from one client address, then one
// every interval. It sits in front of argon2, whose concurrency bound only
// queues guesses, and it is generous enough for an office behind one address.
const (
	signInBurst    = 20
	signInInterval = 3 * time.Second
	signInMaxKeys  = 10000
)

// ReasonSignInThrottled marks a sign-in refused for coming too fast.
const ReasonSignInThrottled = "sign_in_throttled"

// webLoginPath and the invite prefix are the browser's sign-in posts; the web
// package owns their routes and this package sees them on the shared mux.
const webLoginPath = "/login"

// isSignInPost reports whether a request tries a password, an invite secret, a
// pairing code or a signed key: the requests a guesser repeats.
func isSignInPost(r *http.Request) bool {
	if r.Method != http.MethodPost {
		return false
	}
	path := r.URL.Path
	if path == wire.RouteLogin || path == wire.RouteSSHVerify || path == wire.RoutePairRedeem || path == webLoginPath ||
		isInviteTokenPath(path) {
		return true
	}
	rest, ok := strings.CutPrefix(path, core.InvitePathPrefix)
	return ok && rest != "" && !strings.Contains(rest, "/")
}

// throttleSignIn refuses sign-in attempts from a client address past its
// allowance with 429 and Retry-After.
func (rt *Router) throttleSignIn(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isSignInPost(r) {
			next.ServeHTTP(w, r)
			return
		}
		key := ""
		if ip := ClientIPFrom(r.Context()); ip.IsValid() {
			key = ip.String()
		}
		wait := rt.signIns.Take(key)
		if wait == 0 {
			next.ServeHTTP(w, r)
			return
		}
		seconds := int(math.Ceil(wait.Seconds()))
		w.Header().Set(wire.HeaderRetryAfter, strconv.Itoa(seconds))
		message := fmt.Sprintf("too many sign-in attempts from this address; try again in %d seconds", seconds)
		if !strings.HasPrefix(r.URL.Path, wire.APIPrefix+"/") {
			http.Error(w, message, http.StatusTooManyRequests)
			return
		}
		WriteJSON(w, http.StatusTooManyRequests, wire.ErrorEnvelope{Error: wire.ErrorBody{
			Code: core.KindPrecondition, Message: message,
			Details: map[string]any{core.DetailReason: ReasonSignInThrottled},
		}})
	})
}

// newSignInLimiter is the throttle's state, one per router.
func (rt *Router) newSignInLimiter() *ratelimit.Limiter {
	return ratelimit.New(rt.cfg.Clock, signInInterval, signInBurst, signInMaxKeys)
}
