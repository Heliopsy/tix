// SPDX-License-Identifier: AGPL-3.0-or-later

package cmd

import (
	"github.com/spf13/cobra"

	"github.com/heliopsy/tix/internal/core"
)

func taskLevelCmd(g *globals) *cobra.Command {
	var dryRun bool
	cmd := &cobra.Command{
		Use:   "level REF LEVEL",
		Short: "Change a task's access level",
		Long: "Set a task's access level: public, internal, confidential or restricted. A reader whose " +
			"ceiling in the project is below the level finds the task missing everywhere. It needs a " +
			"project manager or a tenant admin, a level at most your own ceiling, and the " +
			"task-access-levels feature flag; an agent may lower a level but never raise it. See " +
			"docs/access-levels.md.\n\n" +
			"Exit codes: 2 bad level or levels off, 3 unknown reference, 5 permission denied.",
		Example: "  tix task level ops-3 confidential\n  tix task level ops-3 internal --dry-run",
		Args:    exactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			ref, err := parseRef(args[0])
			if err != nil {
				return err
			}
			level, err := core.ParseAccessLevel(args[1])
			if err != nil {
				return usagef(cmd, "%v", err)
			}
			if dryRun {
				return g.render(cmd, newPlan("task.level", ref.String(), map[string]any{"level": string(level)}))
			}
			conn, ctx, err := g.dial(cmd)
			if err != nil {
				return err
			}
			task, err := conn.Service.SetTaskLevel(ctx, ref, core.TaskLevelInput{Level: level})
			if err != nil {
				return err
			}
			return g.render(cmd, task)
		},
		ValidArgsFunction: g.completeTaskRefs,
	}
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "report what would change without writing")
	return cmd
}

func memberCeilingCmd(g *globals) *cobra.Command {
	var dryRun bool
	cmd := &cobra.Command{
		Use:   "ceiling ACTOR LEVEL",
		Short: "Set or clear a member's access level ceiling",
		Long: "Set the highest task access level one member, a person or an agent named by handle or ID, " +
			"reaches in place of their role's: public, internal, confidential or restricted. none clears " +
			"it, so the role's applies again. Needs the task-access-levels feature flag. See " +
			"docs/access-levels.md.\n\n" +
			"Exit codes: 2 bad level or levels off, 3 unknown member, 5 permission denied.",
		Example: "  tix member ceiling lena internal\n  tix member ceiling scout public\n  tix member ceiling lena none",
		Args:    exactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			ceiling, err := core.ParseCeiling(args[1])
			if err != nil {
				return usagef(cmd, "%v", err)
			}
			if dryRun {
				return g.render(cmd, newPlan("member.ceiling", args[0], map[string]any{"ceiling": string(ceiling)}))
			}
			conn, ctx, err := g.dial(cmd)
			if err != nil {
				return err
			}
			m, err := conn.Service.SetMemberCeiling(ctx, args[0], core.MemberCeilingInput{Ceiling: ceiling})
			if err != nil {
				return err
			}
			return g.render(cmd, m)
		},
	}
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "report what would change without writing")
	return cmd
}

// ceilingFlag reads a --ceiling style flag: a level, or none to clear.
func ceilingFlag(cmd *cobra.Command, name, value string) (core.AccessLevel, error) {
	l, err := core.ParseCeiling(value)
	if err != nil {
		return "", usagef(cmd, "--%s: %v", name, err)
	}
	return l, nil
}
