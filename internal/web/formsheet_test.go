// SPDX-License-Identifier: AGPL-3.0-or-later

package web_test

import (
	"net/http"
	"strings"
	"testing"
)

// The New project sheet opens a top margin down the screen and is fixed
// there, so the page cannot scroll to its foot. Its height has to leave room
// for that margin, or the bottom of the form, the create button with it,
// lies under the edge of the screen with nothing to scroll.
func TestTheNewProjectSheetFitsUnderItsTopMargin(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	resp := f.as("alice").get("/assets/app.css")
	wantStatus(t, resp, http.StatusOK)

	const top = "min(12vh, 96px)"
	for _, rule := range cssRules(body(t, resp)) {
		if rule.media != "" || !hasSelector(rule.selector, "div.formsheet:popover-open:not(.is-inplace)") {
			continue
		}
		if !strings.Contains(rule.body, "margin: "+top) {
			t.Fatalf("the sheet's top margin changed; update this guard with it: %s", rule.body)
		}
		if !strings.Contains(rule.body, "max-height: calc(100dvh - "+top) {
			t.Errorf("the sheet's height does not leave room for its top margin, so its foot is off the screen: %s", rule.body)
		}
		if !strings.Contains(rule.body, "height: fit-content") {
			t.Errorf("the sheet no longer sizes to its form: %s", rule.body)
		}
		return
	}
	t.Fatal("no rule places the open New project sheet, so this guard reads nothing")
}
