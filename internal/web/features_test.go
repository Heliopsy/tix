// SPDX-License-Identifier: AGPL-3.0-or-later

package web_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/service"
)

// featureRow is one flag's row of the feature flags screen and nothing else.
func featureRow(t *testing.T, page, name string) string {
	t.Helper()
	return between(t, page, `<tr id="feature-`+name+`"`, "</tr>")
}

func TestTheFeatureFlagsScreenTurnsAFlagOnAndBack(t *testing.T) {
	t.Parallel()
	f := newFixtureService(t, []service.Option{service.WithFeatureRegistry(core.MustFeatureRegistry(
		core.FeatureFlag{Name: "web-thing", Description: "Shown on the screen.", Stage: core.FeatureExperimental}))})
	b := f.as("alice")

	row := featureRow(t, b.page("/admin/features"), "web-thing")
	if !strings.Contains(row, "Shown on the screen.") || !strings.Contains(row, `name="enabled" value="on"`) ||
		strings.Contains(row, `action="/admin/features/unset"`) {
		t.Fatalf("an untouched off flag's row:\n%s", row)
	}

	resp := b.postFrom("/admin/features", "/admin/features/set", url.Values{"name": {"web-thing"}, "enabled": {"on"}})
	_ = resp.Body.Close()
	wantStatus(t, resp, http.StatusSeeOther)
	row = featureRow(t, b.page("/admin/features"), "web-thing")
	if !strings.Contains(row, "set for this tenant") || !strings.Contains(row, `name="enabled" value="off"`) ||
		!strings.Contains(row, `action="/admin/features/unset"`) {
		t.Fatalf("after turning it on the row reads:\n%s", row)
	}

	resp = b.postFrom("/admin/features", "/admin/features/unset", url.Values{"name": {"web-thing"}})
	_ = resp.Body.Close()
	wantStatus(t, resp, http.StatusSeeOther)
	if row = featureRow(t, b.page("/admin/features"), "web-thing"); strings.Contains(row, "set for this tenant") {
		t.Errorf("after clearing, the row still reads as the tenant's:\n%s", row)
	}
}

func TestTheFeatureFlagsScreenSaysWhenNoFlagIsDeclared(t *testing.T) {
	t.Parallel()
	f := newFixtureService(t, []service.Option{service.WithFeatureRegistry(core.MustFeatureRegistry())})
	page := f.as("alice").page("/admin/features")
	if body := between(t, page, `<section id="features"`, "</section>"); !strings.Contains(body, "declares no feature flags yet") {
		t.Errorf("the empty screen says nothing:\n%s", body)
	}
}
