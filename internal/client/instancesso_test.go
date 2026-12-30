// SPDX-License-Identifier: AGPL-3.0-or-later

package client

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/wire"
)

func TestInstanceSSOCallsIssueTheExpectedRequests(t *testing.T) {
	ctx := context.Background()
	answer := func(body string) func(http.ResponseWriter, *http.Request) {
		return func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set(wire.HeaderContentType, wire.ContentJSON)
			_, _ = io.WriteString(w, body)
		}
	}
	instance := `{"id":"i1","key":"corp","kind":"oidc"}`
	optIn := `{"key":"corp","kind":"oidc","opted_in":true}`
	for _, tc := range []struct {
		name, method, path, body string
		call                     func(*Client) error
	}{
		{"list", http.MethodGet, wire.RouteInstanceSSOProviders, `{"items":[` + instance + `]}`,
			func(c *Client) error { _, err := c.ListInstanceSSOProviders(ctx); return err }},
		{"get", http.MethodGet, wire.APIPrefix + "/instance/sso/providers/corp", instance,
			func(c *Client) error { _, err := c.GetInstanceSSOProvider(ctx, "corp"); return err }},
		{"create", http.MethodPost, wire.RouteInstanceSSOProviders, instance,
			func(c *Client) error {
				_, err := c.CreateInstanceSSOProvider(ctx, core.CreateInstanceSSOProviderInput{Key: "corp"})
				return err
			}},
		{"update", http.MethodPatch, wire.APIPrefix + "/instance/sso/providers/corp", instance,
			func(c *Client) error {
				_, err := c.UpdateInstanceSSOProvider(ctx, "corp", core.UpdateInstanceSSOProviderInput{})
				return err
			}},
		{"opt-ins", http.MethodGet, wire.RouteSSOOptIns, `{"items":[` + optIn + `]}`,
			func(c *Client) error { _, err := c.ListSSOOptIns(ctx); return err }},
		{"opt in", http.MethodPut, wire.APIPrefix + "/sso/instance/corp", optIn,
			func(c *Client) error { _, err := c.SetSSOOptIn(ctx, "corp", core.SetSSOOptInInput{}); return err }},
		{"opt out", http.MethodDelete, wire.APIPrefix + "/sso/instance/corp", `{"key":"corp"}`,
			func(c *Client) error { _, err := c.DeleteSSOOptIn(ctx, "corp"); return err }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, got := newClient(t, answer(tc.body))
			if err := tc.call(c); err != nil {
				t.Fatalf("%s: %v", tc.name, err)
			}
			if got.method != tc.method || got.path != tc.path {
				t.Errorf("request = %s %s, want %s %s", got.method, got.path, tc.method, tc.path)
			}
		})
	}
	c, got := newClient(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	if err := c.DeleteInstanceSSOProvider(ctx, "corp"); err != nil || got.method != http.MethodDelete {
		t.Errorf("delete = %v, %s", err, got.method)
	}
}
