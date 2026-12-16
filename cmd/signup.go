// SPDX-License-Identifier: AGPL-3.0-or-later

package cmd

import (
	"strings"

	"github.com/heliopsy/tix/internal/client"
	"github.com/heliopsy/tix/internal/core"
	"github.com/spf13/cobra"
)

// newSignUpCmd builds the command that creates one's own account on a server
// that offers sign-up.
func newSignUpCmd(g *globals) *cobra.Command {
	var email, password, handle, name string
	cmd := &cobra.Command{
		Use:   "signup",
		Short: "Create your own account on a server that offers sign-up",
		Long: "Create an account for yourself on the server, where its operator turned sign-up on " +
			"(auth.signup.mode open or domains). The account joins the one tenant the server names in " +
			"auth.signup.tenant, with the role auth.signup.role gives (viewer unless member).\n\n" +
			"The answer is the same whether the address was free or already had an account, so it never " +
			"says which. Nothing signs you in: run tix login with the same address and password next. A " +
			"handle already in use gets a number added; tix whoami shows the one you got.\n\n" +
			"--password - reads the password from standard input. Left out on a terminal, it is asked for " +
			"twice without echo. With --tenant KEY the request names that tenant in the X-Tix-Tenant header, " +
			"for a host serving several.\n\n" +
			"Exit codes: 2 invalid input or an address outside the accepted domains, 3 sign-up not offered " +
			"on this server or tenant, 6 too many sign-ups from this address.",
		Example: "  tix --server https://tix.example signup --email ada@example.com\n" +
			"  printf %s \"$PW\" | tix --server https://tix.example signup --email ada@example.com --password -",
		GroupID: "setup",
		Args:    noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if strings.TrimSpace(email) == "" {
				return usagef(cmd, "--email is required")
			}
			secret, err := g.signUpPassword(cmd, password)
			if err != nil {
				return err
			}
			conn, ctx, err := g.dialAnonymous(cmd)
			if err != nil {
				return err
			}
			svc := conn.Service
			if remote, ok := svc.(*client.Client); ok && strings.TrimSpace(g.tenant) != "" {
				svc = remote.WithTenantHeader(strings.ToLower(strings.TrimSpace(g.tenant)))
			}
			receipt, err := svc.SignUp(ctx, core.SignUpInput{Email: email, Password: secret, Handle: handle,
				DisplayName: name})
			if err != nil {
				return err
			}
			return g.render(cmd, receipt)
		},
	}
	cmd.Flags().StringVar(&email, "email", "", "your sign-in address")
	cmd.Flags().StringVar(&password, "password", "", "password, or - to read standard input; asked for on a terminal when left out")
	cmd.Flags().StringVar(&handle, "handle", "", "the handle you would like; empty takes it from the address")
	cmd.Flags().StringVar(&name, "name", "", "your display name")
	return cmd
}

// signUpPassword is the password a sign-up sends: the flag's value, standard
// input for "-", or asked for twice on a terminal.
func (g *globals) signUpPassword(cmd *cobra.Command, value string) (string, error) {
	if value != "" {
		return passwordArg(cmd, value)
	}
	if !onATerminal(cmd) {
		return "", usagef(cmd, "--password is required without a terminal; pass - to read standard input")
	}
	first, err := g.askSecret(cmd, "password: ")
	if err != nil {
		return "", err
	}
	second, err := g.askSecret(cmd, "password again: ")
	if err != nil {
		return "", err
	}
	if first != second {
		return "", core.Invalid("the two passwords differ; nothing was sent")
	}
	return first, nil
}
