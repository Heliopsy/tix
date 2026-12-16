// SPDX-License-Identifier: AGPL-3.0-or-later

package config

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

func TestSignupIsOffByDefault(t *testing.T) {
	got := Defaults().Auth.Signup
	if got.Mode != "off" || got.Role != "viewer" || got.Tenant != "" || len(got.Domains) != 0 {
		t.Fatalf("default auth.signup = %+v, want off as viewer with no tenant", got)
	}
	if Defaults().Auth.Signup.Policy().Enabled() {
		t.Fatal("the default policy offers sign-up")
	}
	home, dir := t.TempDir(), t.TempDir()
	r := mustLoad(t, Options{Dir: dir, Home: home, Environ: environ(map[string]string{"HOME": home})})
	if r.Config.Auth.Signup.Policy().Enabled() {
		t.Fatalf("a configuration that says nothing offers sign-up: %+v", r.Config.Auth.Signup)
	}
}

func TestSignupResolvesFromEveryLayer(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	env := mustLoad(t, Options{Dir: dir, Home: home, Environ: environ(map[string]string{"HOME": home,
		"TIX_AUTH_SIGNUP_MODE": "domains", "TIX_AUTH_SIGNUP_TENANT": "Community",
		"TIX_AUTH_SIGNUP_ROLE": "member", "TIX_AUTH_SIGNUP_DOMAINS": "Example.org, uni.test"})})
	want := core.SignUpPolicy{Mode: core.SignUpDomains, Tenant: "community", Role: core.RoleMember,
		Domains: []string{"example.org", "uni.test"}}
	if got := env.Config.Auth.Signup.Policy(); got.Mode != want.Mode || got.Tenant != want.Tenant ||
		got.Role != want.Role || !slices.Equal(got.Domains, want.Domains) {
		t.Errorf("from the environment: %+v, want %+v", got, want)
	}
	for _, key := range []string{"auth.signup.mode", "auth.signup.tenant", "auth.signup.role", "auth.signup.domains"} {
		if env.Source(key) != LayerEnv {
			t.Errorf("%s came from %q, want the environment", key, env.Source(key))
		}
	}

	write(t, filepath.Join(dir, ".tix.yaml"), "auth:\n  signup:\n    mode: open\n    tenant: acme\n")
	file := mustLoad(t, Options{Dir: dir, Home: home, Environ: environ(map[string]string{"HOME": home})})
	if p := file.Config.Auth.Signup.Policy(); p.Mode != core.SignUpOpen || p.Tenant != "acme" ||
		p.RoleOrDefault() != core.RoleViewer {
		t.Errorf("from a file: %+v", p)
	}

	flags := mustLoad(t, Options{Dir: dir, Home: home, Environ: environ(map[string]string{"HOME": home}),
		Flags: map[string]string{"auth.signup.mode": "off"}})
	if flags.Config.Auth.Signup.Policy().Enabled() || flags.Source("auth.signup.mode") != LayerFlag {
		t.Errorf("a flag did not turn the file's sign-up off: %+v from %q", flags.Config.Auth.Signup,
			flags.Source("auth.signup.mode"))
	}
}

func TestSignupValidation(t *testing.T) {
	for _, tc := range []struct {
		name string
		set  Signup
		key  string
	}{
		{"off needs nothing", Signup{Mode: "off"}, ""},
		{"off ignores the rest", Signup{Mode: "off", Role: "admin", Domains: []string{"not a domain"}}, ""},
		{"empty mode reads as off", Signup{}, ""},
		{"open with a tenant", Signup{Mode: "open", Tenant: "acme"}, ""},
		{"open as member", Signup{Mode: "open", Tenant: "acme", Role: "member"}, ""},
		{"mode in capitals", Signup{Mode: "OPEN", Tenant: "acme"}, ""},
		{"domains with domains", Signup{Mode: "domains", Tenant: "acme", Domains: []string{"example.org", "xn--bcher-kva.example"}}, ""},
		{"unknown mode", Signup{Mode: "everyone", Tenant: "acme"}, "auth.signup.mode"},
		{"open without a tenant", Signup{Mode: "open"}, "auth.signup.tenant"},
		{"domains without a tenant", Signup{Mode: "domains", Domains: []string{"example.org"}}, "auth.signup.tenant"},
		{"admin role", Signup{Mode: "open", Tenant: "acme", Role: "admin"}, "auth.signup.role"},
		{"unknown role", Signup{Mode: "open", Tenant: "acme", Role: "owner"}, "auth.signup.role"},
		{"domains without domains", Signup{Mode: "domains", Tenant: "acme"}, "auth.signup.domains"},
		{"domains under open", Signup{Mode: "open", Tenant: "acme", Domains: []string{"example.org"}}, "auth.signup.domains"},
		{"an address for a domain", Signup{Mode: "domains", Tenant: "acme", Domains: []string{"a@example.org"}}, "auth.signup.domains"},
		{"a url for a domain", Signup{Mode: "domains", Tenant: "acme", Domains: []string{"https://example.org"}}, "auth.signup.domains"},
		{"a single label", Signup{Mode: "domains", Tenant: "acme", Domains: []string{"localhost"}}, "auth.signup.domains"},
		{"a wildcard", Signup{Mode: "domains", Tenant: "acme", Domains: []string{"*.example.org"}}, "auth.signup.domains"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := Defaults()
			cfg.Auth.Signup = tc.set
			err := Validate(&cfg, map[string]Layer{})
			if tc.key == "" {
				if err != nil {
					t.Fatalf("Validate = %v, want accepted", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.key) {
				t.Fatalf("Validate = %v, want a refusal naming %s", err, tc.key)
			}
		})
	}
}
