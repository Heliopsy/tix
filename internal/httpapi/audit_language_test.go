// SPDX-License-Identifier: AGPL-3.0-or-later

package httpapi_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/httpapi"
	"github.com/heliopsy/tix/internal/wire"
)

// localized sends one GET with Accept-Language set.
func (f *apiFixture) localized(path, lang string) *http.Response {
	f.t.Helper()
	req, err := http.NewRequest(http.MethodGet, f.server.URL+path, nil)
	if err != nil {
		f.t.Fatalf("building request: %v", err)
	}
	req.Host = f.hostA
	req.Header.Set(wire.HeaderAuth, "Bearer "+f.tokenA)
	if lang != "" {
		req.Header.Set("Accept-Language", lang)
	}
	resp, err := f.server.Client().Do(req)
	if err != nil {
		f.t.Fatalf("sending GET %s: %v", path, err)
	}
	return resp
}

func TestAuditWordsFollowAcceptLanguage(t *testing.T) {
	f := newFixture(t)
	task := f.createTask("worded in the reader's language")

	for _, tc := range []struct {
		lang, created, kind, action, source string
	}{
		{"", " created " + strings.ToUpper(task.Ref), "Tasks", "Task create", "Terminal interface"},
		{"es, it;q=0.9", " created ", "Tasks", "Task create", "Terminal interface"},
		{"bg-BG,bg;q=0.9", " създаде ", "Задачи", "Задача: създаване", "Терминален интерфейс"},
	} {
		var page struct {
			Items []core.AuditEntry `json:"items"`
		}
		resp := f.localized(wire.RouteAudit+"?display=true&action=task.create&task="+task.Ref, tc.lang)
		mustStatus(t, resp, http.StatusOK)
		decodeBody(t, resp, &page)
		if len(page.Items) != 1 || page.Items[0].Display == nil {
			t.Fatalf("%q: the listing = %+v, want the one create with its display", tc.lang, page.Items)
		}
		if d := page.Items[0].Display; !strings.Contains(d.Summary, tc.created) || d.KindLabel != tc.kind || d.Verb != "create" {
			t.Errorf("%q: display = %+v, want %q and %s", tc.lang, d, tc.created, tc.kind)
		}

		var facets core.AuditFacets
		resp = f.localized(wire.RouteAuditFacets, tc.lang)
		mustStatus(t, resp, http.StatusOK)
		decodeBody(t, resp, &facets)
		if facets.Kinds[0].Type != "task" || facets.Kinds[0].Label != tc.kind {
			t.Errorf("%q: first kind = %+v", tc.lang, facets.Kinds[0])
		}
		if facets.Actions[0].Value != "task.create" || facets.Actions[0].Label != tc.action {
			t.Errorf("%q: first action = %+v", tc.lang, facets.Actions[0])
		}
		var tui string
		for _, s := range facets.Sources {
			if s.Value == string(core.SourceTUI) {
				tui = s.Label
			}
		}
		if tui != tc.source {
			t.Errorf("%q: the terminal interface reads %q, want %q", tc.lang, tui, tc.source)
		}
	}
}

// A folded run is worded in the reader's language too.
func TestAFoldedRunFollowsAcceptLanguage(t *testing.T) {
	f := newFixture(t)
	task := f.createTask("worked through in Bulgarian")
	for _, body := range []string{"one", "two"} {
		resp := f.call(http.MethodPost, "/api/v1/tasks/"+task.Ref+"/comments", httpapi.CommentRequest{Body: body})
		mustStatus(t, resp, http.StatusCreated)
		_ = resp.Body.Close()
	}
	for _, lang := range []string{"", "bg"} {
		var page struct {
			Items []core.AuditEntry `json:"items"`
		}
		resp := f.localized(wire.RouteAudit+"?fold=true&task="+task.Ref, lang)
		mustStatus(t, resp, http.StatusOK)
		decodeBody(t, resp, &page)
		if len(page.Items) == 0 || page.Items[0].Display == nil || page.Items[0].Display.Run == nil {
			t.Fatalf("%q: the listing carries no run: %+v", lang, page.Items)
		}
		summary := page.Items[0].Display.Run.Summary
		if english := strings.Contains(summary, " created "); english != (lang == "") {
			t.Errorf("%q: the run reads %q", lang, summary)
		}
	}
}
