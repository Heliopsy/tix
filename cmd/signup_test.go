// SPDX-License-Identifier: AGPL-3.0-or-later

package cmd

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

// signUpRun runs the CLI on c's database with extra environment, as a server
// configured for sign-up would read it.
func signUpRun(c *cli, stdin string, env []string, args ...string) result {
	c.t.Helper()
	var out, errb bytes.Buffer
	code := Run(args, strings.NewReader(stdin), &out, &errb, append(c.environ(), env...), c.home)
	return result{code: code, out: out.String(), err: errb.String()}
}

// openSignUpEnv turns sign-up on for the local database's tenant.
var openSignUpEnv = []string{"TIX_AUTH_SIGNUP_MODE=open", "TIX_AUTH_SIGNUP_TENANT=default", "TIX_AUTH_SIGNUP_ROLE=member"}

func TestSignUpIsNotFoundWhileOff(t *testing.T) {
	c := newCLI(t)
	c.mustRun("user", "ls")
	got := signUpRun(c, stdinPassword+"\n", nil, "signup", "--email", "ada@example.com", "--password", "-")
	if got.code != core.ExitNotFound {
		t.Fatalf("signup while off exited %d (%s), want %d", got.code, got.err, core.ExitNotFound)
	}
	if signsIn(c, "ada@example.com", stdinPassword) {
		t.Fatal("signup while off created an account")
	}
}

func TestSignUpCreatesAnAccountThatSignsIn(t *testing.T) {
	c := newCLI(t)
	c.mustRun("user", "ls")
	got := signUpRun(c, stdinPassword+"\n", openSignUpEnv, "signup", "--email", "Ada@Example.com",
		"--handle", "ada", "--name", "Ada", "--password", "-", "-o", "json")
	if got.code != core.ExitOK {
		t.Fatalf("signup exited %d: %s", got.code, got.err)
	}
	var receipt core.SignUpReceipt
	if err := json.Unmarshal([]byte(got.out), &receipt); err != nil || receipt.Email != "ada@example.com" {
		t.Fatalf("signup printed %q (%v)", got.out, err)
	}
	if !signsIn(c, "ada@example.com", stdinPassword) {
		t.Fatal("the signed-up account does not sign in")
	}
	listed := c.mustRun("member", "ls", "-o", "json").out
	if !strings.Contains(listed, `"member"`) {
		t.Errorf("the account is not listed as a member: %s", listed)
	}

	again := signUpRun(c, "another-long-password\n", openSignUpEnv, "signup", "--email", "ada@example.com",
		"--password", "-", "-o", "json")
	if again.code != core.ExitOK || again.out != got.out {
		t.Errorf("a taken address answered %d %q, a free one %q", again.code, again.out, got.out)
	}
}

func TestSignUpRefusesBadInput(t *testing.T) {
	c := newCLI(t)
	c.mustRun("user", "ls")
	domains := []string{"TIX_AUTH_SIGNUP_MODE=domains", "TIX_AUTH_SIGNUP_TENANT=default",
		"TIX_AUTH_SIGNUP_DOMAINS=example.org"}
	for _, tc := range []struct {
		name  string
		env   []string
		stdin string
		args  []string
	}{
		{"no email", openSignUpEnv, stdinPassword + "\n", []string{"signup", "--password", "-"}},
		{"short password", openSignUpEnv, "short\n", []string{"signup", "--email", "a@example.com", "--password", "-"}},
		{"no password and no terminal", openSignUpEnv, "", []string{"signup", "--email", "a@example.com"}},
		{"unlisted domain", domains, stdinPassword + "\n", []string{"signup", "--email", "a@example.com", "--password", "-"}},
		{"admin role configured", append(openSignUpEnv, "TIX_AUTH_SIGNUP_ROLE=admin"), stdinPassword + "\n",
			[]string{"signup", "--email", "b@example.com", "--password", "-"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := signUpRun(c, tc.stdin, tc.env, tc.args...)
			if got.code != core.ExitUsage {
				t.Fatalf("exited %d (%s), want %d", got.code, got.err, core.ExitUsage)
			}
		})
	}
	if signsIn(c, "a@example.com", stdinPassword) || signsIn(c, "b@example.com", stdinPassword) {
		t.Fatal("a refused signup created an account")
	}
}
