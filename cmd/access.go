// SPDX-License-Identifier: AGPL-3.0-or-later

package cmd

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/output"
)

func init() { builders = append(builders, newAccessCmd) }

// newAccessCmd groups the commands that look into who may do what.
func newAccessCmd(g *globals) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "access",
		Short:   "Explain who may see and change what",
		GroupID: "admin",
	}
	cmd.AddCommand(accessExplainCmd(g))
	return cmd
}

func accessExplainCmd(g *globals) *cobra.Command {
	var action string
	cmd := &cobra.Command{
		Use:   "explain [SUBJECT] TARGET",
		Short: "Explain whether a subject may act on a task or project, and why",
		Long: "Answer whether SUBJECT may perform an action on TARGET with the verdict the real request would " +
			"get, allowed, refused or hidden (answered as not found), and every factor that decided it: the " +
			"tenant role, the restricted project and the grant that decides there, with the group and the SSO " +
			"provider or SCIM it came from, the ceiling and where it came from, the task's level, the " +
			"visibility modes, the token's scopes, pin and require_claim, and which feature flags are on. A " +
			"refusal names the first factor that refused and what would change it.\n\n" +
			"SUBJECT is a handle, token:NAME or a token's identifier; without it the command explains your " +
			"own credential. An agent named by handle is explained as the widest token it could hold. TARGET " +
			"is a task reference or a project key. --action names any action that applies, such as update, " +
			"transition, claim, delete or level; it defaults to reading the target.\n\n" +
			"Anybody explains themselves. Explaining somebody else needs a tenant admin, a manager of the " +
			"target's project or the agent's owner, and is audited. A target you cannot read yourself answers " +
			"as if it did not exist. See docs/access-explain.md.\n\n" +
			"Exit codes: 2 bad action, 3 unknown subject or target, 5 not allowed to explain that subject.",
		Example: "  tix access explain ops-3\n  tix access explain ci-bot ops-3 --action claim\n" +
			"  tix access explain token:deploy ops -o json\n  tix access explain lena ops-3 --action update",
		Args: rangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			in := core.AccessExplainInput{Target: args[len(args)-1], Action: action}
			if len(args) == 2 {
				in.Subject = args[0]
			}
			conn, ctx, err := g.dial(cmd)
			if err != nil {
				return err
			}
			out, err := conn.Service.ExplainAccess(ctx, in)
			if err != nil {
				return err
			}
			if g.formatName() != output.FormatTable {
				return g.render(cmd, out)
			}
			return writeExplanation(cmd.OutOrStdout(), out)
		},
	}
	cmd.Flags().StringVar(&action, "action", "", "action to explain, such as update or task.claim (default: read)")
	_ = cmd.RegisterFlagCompletionFunc("action", fixedCompletion([]string{
		"read", "update", "transition", "claim", "delete", "reclaim", "approve", "level", "comment.write",
		"artifact.write", "project.write", "project.grant", "task.create",
	}))
	return cmd
}

// writeExplanation renders an explanation for a person: the verdict, the
// refusal and its fix, then every factor in order.
func writeExplanation(w io.Writer, e *core.AccessExplanation) error {
	e = output.ForDisplay(e)
	who := e.Subject.Handle
	if e.Subject.TokenName != "" {
		who = "token " + e.Subject.TokenName + " (" + e.Subject.Handle + ")"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s: %s %s %s\n", strings.ToUpper(string(e.Verdict)), who, e.Action, e.Target.Ref)
	fmt.Fprintf(&b, "as %s\n", e.Subject.Credential)
	if e.Refusal != nil {
		fmt.Fprintf(&b, "refused by %s: %s\n", e.Refusal.Factor, e.Refusal.Summary)
		if e.Refusal.Fix != "" {
			fmt.Fprintf(&b, "would change it: %s\n", e.Refusal.Fix)
		}
	}
	b.WriteString("\n")
	for i, f := range e.Factors {
		fmt.Fprintf(&b, "%2d. %-8s %-15s %s\n", i+1, f.Outcome, f.Factor, f.Summary)
		if f.Source != "" {
			fmt.Fprintf(&b, "    %-24s from %s\n", "", f.Source)
		}
		if f.Fix != "" && f.Outcome == core.FactorRefuses {
			fmt.Fprintf(&b, "    %-24s fix: %s\n", "", f.Fix)
		}
	}
	_, err := io.WriteString(w, b.String())
	return err
}
