// SPDX-License-Identifier: AGPL-3.0-or-later

package cmd

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/sso/ssotest"
)

func TestInstanceSSOCommands(t *testing.T) {
	c := newCLI(t)
	c.mustRun("project", "create", "web", "Web")
	idp := ssotest.NewOIDC(t, time.Now)
	env := []string{totpKey}
	added := runStdinEnv(c, idp.ClientSecret+"\n", env, "global-admin", "sso", "add", "corp", "--kind", "oidc",
		"--name", "Corp", "--issuer", idp.Issuer(), "--client-id", idp.ClientID, "--client-secret", "-",
		"--groups-claim", "groups", "--allowed-domain", "example.com", "-o", "json")
	if added.code != core.ExitOK || strings.Contains(added.out+added.err, idp.ClientSecret) {
		t.Fatalf("global-admin sso add exited %d or printed the secret\nstdout: %s\nstderr: %s", added.code,
			added.out, added.err)
	}
	var inst core.InstanceSSOProvider
	if err := json.Unmarshal([]byte(added.out), &inst); err != nil || !inst.SecretSet || inst.GroupsClaim != "groups" {
		t.Fatalf("added instance provider = %+v, %v", inst, err)
	}
	if got := c.mustRunEnv(env, "global-admin", "sso", "ls", "-o", "json"); !strings.Contains(got.out, `"corp"`) {
		t.Errorf("global-admin sso ls does not list corp:\n%s", got.out)
	}
	edited := c.mustRunEnv(env, "global-admin", "sso", "edit", "corp", "--name", "Corp ID", "--scope", "openid",
		"--allowed-domain", "", "--enabled=true", "-o", "json")
	var after core.InstanceSSOProvider
	if err := json.Unmarshal([]byte(edited.out), &after); err != nil || after.DisplayName != "Corp ID" ||
		len(after.AllowedDomains) != 0 || len(after.Scopes) != 1 {
		t.Errorf("edited instance provider = %+v, %v", after, err)
	}
	if got := c.mustRunEnv(env, "global-admin", "sso", "show", "corp", "-o", "json"); !strings.Contains(got.out, "Corp ID") {
		t.Errorf("global-admin sso show:\n%s", got.out)
	}

	if got := runEnv(c, env, "tenant", "sso", "instance", "ls"); got.code != core.ExitPrecondtion {
		t.Errorf("instance ls with the flag off exited %d, want %d", got.code, core.ExitPrecondtion)
	}
	c.mustRun("tenant", "feature", "set", "~", "instance-sso", "on")
	opted := c.mustRunEnv(env, "tenant", "sso", "instance", "opt-in", "corp", "--role-map", "corp-admins=admin",
		"--project-map", "eng=web:member", "--allowed-domain", "example.com", "--default-role", "viewer",
		"--auto-create", "--trust-mfa", "--enabled=true", "-o", "json")
	var in core.SSOOptIn
	if err := json.Unmarshal([]byte(opted.out), &in); err != nil || !in.OptedIn || in.DefaultRole != core.RoleViewer ||
		len(in.ProjectMapping) != 1 || in.ProjectMapping[0].Project != "web" || !in.AutoCreate || !in.TrustMFA {
		t.Fatalf("opt-in = %+v, %v\n%s", in, err, opted.out)
	}
	if got := c.mustRunEnv(env, "tenant", "sso", "instance", "ls", "-o", "json"); !strings.Contains(got.out, "corp-admins") {
		t.Errorf("instance ls does not carry the mapping:\n%s", got.out)
	}
	for _, bad := range [][]string{
		{"--project-map", "eng"},
		{"--project-map", "eng=web:member:secretish"},
		{"--role-map", "corp-admins"},
	} {
		args := append([]string{"tenant", "sso", "instance", "opt-in", "corp"}, bad...)
		if got := runEnv(c, env, args...); got.code != core.ExitUsage {
			t.Errorf("opt-in %v exited %d, want usage", bad, got.code)
		}
	}
	if got := c.mustRunEnv(env, "tenant", "sso", "instance", "opt-out", "corp", "--dry-run", "-o", "json"); !strings.Contains(got.out, "sso.instance.opt_out") {
		t.Errorf("opt-out --dry-run:\n%s", got.out)
	}
	out := c.mustRunEnv(env, "tenant", "sso", "instance", "opt-out", "corp", "-o", "json")
	var cleared core.SSOOptOut
	if err := json.Unmarshal([]byte(out.out), &cleared); err != nil || cleared.Key != "corp" {
		t.Errorf("opt-out = %+v, %v\n%s", cleared, err, out.out)
	}
	if got := c.mustRunEnv(env, "global-admin", "sso", "rm", "corp", "--dry-run", "-o", "json"); !strings.Contains(got.out, "sso.instance.delete") {
		t.Errorf("rm --dry-run:\n%s", got.out)
	}
	c.mustRunEnv(env, "global-admin", "sso", "rm", "corp")
	if got := runEnv(c, env, "global-admin", "sso", "show", "corp"); got.code != core.ExitNotFound {
		t.Errorf("show after rm exited %d, want not found", got.code)
	}
}
