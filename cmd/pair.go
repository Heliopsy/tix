// SPDX-License-Identifier: AGPL-3.0-or-later

package cmd

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/output"
	"github.com/heliopsy/tix/internal/qr"
)

func init() { builders = append(builders, newPairCmd) }

// newPairCmd builds the command that pairs the tix mobile app.
func newPairCmd(g *globals) *cobra.Command {
	var actor, project, expires, name, publicURL string
	var scopes []string
	var requireClaim bool
	cmd := &cobra.Command{
		Use:   "pair",
		Short: "Show a code the tix mobile app scans to connect",
		Long: "Create a one-time pairing code and draw it as a QR code for the tix mobile app, with the " +
			"tix://pair link it holds printed as text.\n\n" +
			"Alone it signs you in on the app, as a sign-in would: your second factor is asked for on the " +
			"phone where the tenant requires one or you have one. A context's API token cannot sign its " +
			"person in elsewhere, so run it over ssh (ssh KEY@HOST pair) or use the browser's settings. " +
			"With --scope it gives the app a token " +
			"instead, for you or for the actor --actor names, such as a service account, and needs what " +
			"tix token create needs. The code works once, for ten minutes, and holds no token or password.\n\n" +
			"The link carries the address the command reached the server at, or server.public_url. " +
			"--public-url names the address the phone reaches instead.\n\n" +
			"The QR code goes to standard error where the terminal has colour; the link goes to standard " +
			"output. -o json prints the whole pairing, code included.\n\n" +
			"Exit codes: 2 unknown scope or unreadable expiry, 3 unknown project or actor, 4 token name in " +
			"use, 5 permission denied, 6 no address known for the link.",
		Example: "  tix pair\n" +
			"  tix pair --actor ci-bot --scope task:read --scope task:claim --expires 30d\n" +
			"  tix pair --public-url https://tix.example.com -o json",
		GroupID: "setup",
		Args:    noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			in := core.CreatePairingInput{ActorID: actor, Name: name, ProjectID: project,
				Scopes: toScopes(scopes), RequireClaim: requireClaim}
			if len(scopes) > 0 {
				expiry, err := parseExpiry(expires, time.Now())
				if err != nil {
					return err
				}
				in.ExpiresAt = expiry
			}
			conn, ctx, err := g.dial(cmd)
			if err != nil {
				return err
			}
			issued, err := conn.Service.CreatePairing(ctx, in)
			if err != nil {
				return err
			}
			if publicURL != "" {
				issued.At(publicURL)
			}
			if g.formatName() != output.FormatTable {
				return g.render(cmd, issued)
			}
			return g.showPairing(cmd, issued)
		},
	}
	f := cmd.Flags()
	f.StringSliceVar(&scopes, "scope", nil, "pair a token with this scope instead of signing in, repeatable")
	f.StringVar(&actor, "actor", "", "actor the token acts as, by handle or identifier, such as a service account")
	f.StringVar(&project, "project", "", "restrict the token to one project, by key or identifier")
	f.StringVar(&name, "name", "", "the token's name; empty names it after the time of pairing")
	f.StringVar(&expires, "expires", DefaultTokenExpiry,
		"when the token stops working: a duration such as 90d, a date, an RFC3339 timestamp, or never")
	f.BoolVar(&requireClaim, "require-claim", false,
		"refuse changes to a task unless the token's actor holds a live claim on it")
	f.StringVar(&publicURL, "public-url", "", "the address the phone reaches this server at, for the link")
	_ = cmd.RegisterFlagCompletionFunc("scope", fixedCompletion(scopeNames()))
	return cmd
}

// showPairing draws the pairing for a person at a terminal: the QR code on
// standard error where it can be drawn, and the link on standard output.
func (g *globals) showPairing(cmd *cobra.Command, issued *core.IssuedPairing) error {
	if issued.Link == "" {
		return core.Precondition("no address is known for this server, so there is no link to scan; " +
			"pass --public-url with the address the phone reaches, or set server.public_url")
	}
	errw := cmd.ErrOrStderr()
	if output.NewPainter(g.colorMode(), errw).Enabled() {
		symbol, err := qr.Encode(issued.Link)
		if err == nil {
			_, _ = fmt.Fprint(errw, symbol.Terminal())
		} else {
			g.diag(cmd, "the link will not fit in a scannable code: %v", err)
		}
	}
	_, _ = fmt.Fprintln(cmd.OutOrStdout(), issued.Link)
	what := "signs the app in as " + issued.ActorHandle
	if issued.Kind == core.PairingToken {
		what = fmt.Sprintf("gives the app the token %s, acting as %s", issued.TokenName, issued.ActorHandle)
	}
	g.diag(cmd, "scan it with the tix app: it %s, works once, and expires at %s",
		what, issued.ExpiresAt.Local().Format("15:04"))
	return nil
}
