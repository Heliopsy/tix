// SPDX-License-Identifier: AGPL-3.0-or-later

package cmd

import (
	"strings"

	"github.com/heliopsy/tix/internal/core"
	"github.com/spf13/cobra"
)

// projectRoleList renders the project roles for help text and errors.
func projectRoleList() string {
	parts := make([]string, len(core.ProjectRoles))
	for i, r := range core.ProjectRoles {
		parts[i] = string(r)
	}
	return strings.Join(parts, ", ")
}

// completeGrantArgs offers project keys for KEY and the roles for ROLE.
func (g *globals) completeGrantArgs(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	switch len(args) {
	case 0:
		return g.completeProjectKeys(cmd, args, toComplete)
	case 2:
		return strings.Split(projectRoleList(), ", "), cobra.ShellCompDirectiveNoFileComp
	default:
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
}

// completeProjectKeyOnly offers project keys for the first argument alone.
func (g *globals) completeProjectKeyOnly(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	return g.completeProjectKeys(cmd, args, toComplete)
}

func projectAccessCmd(g *globals) *cobra.Command {
	return &cobra.Command{
		Use:   "access KEY",
		Short: "Show who may use a project",
		Long: "Show whether a project is restricted and the grants on it. A grant gives one person, agent or " +
			"group a role in the project in place of what their tenant role gives them there. Only a manager " +
			"of the project or a tenant admin may read this.\n\n" +
			"Exit codes: 3 unknown project, or one you cannot see, 5 permission denied.",
		Example: "  tix project access ops\n  tix project access ops -o json",
		Args:    exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			conn, ctx, err := g.dial(cmd)
			if err != nil {
				return err
			}
			access, err := conn.Service.GetProjectAccess(ctx, args[0])
			if err != nil {
				return err
			}
			return g.render(cmd, access)
		},
		ValidArgsFunction: g.completeProjectKeyOnly,
	}
}

func projectGrantCmd(g *globals) *cobra.Command {
	var dryRun bool
	var ceiling string
	cmd := &cobra.Command{
		Use:   "grant KEY SUBJECT ROLE",
		Short: "Give someone a role in a project",
		Long: "Give a person or agent (by handle) or a group (group:NAME) a role in a project: " + projectRoleList() +
			". Each role holds everything the one before it does. none hides the project from the subject, " +
			"and a grant replaces what their tenant role gives them there. Granting again changes the role and " +
			"keeps the grant's ceiling unless --ceiling names one.\n\n" +
			"--ceiling caps the task access levels the grant reaches in the project, at most your own " +
			"ceiling there; none clears it, so the subject keeps their own. It needs the " +
			"task-access-levels flag; see docs/access-levels.md.\n\n" +
			"Exit codes: 2 invalid subject or role, 3 unknown project, project you cannot see or unknown handle, " +
			"5 permission denied.",
		Example: "  tix project grant ops bob member\n  tix project grant ops group:platform maintainer\n" +
			"  tix project grant ops contractor none",
		Args: exactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			in := core.ProjectGrantInput{Subject: args[1], Role: core.ProjectRole(args[2])}
			if cmd.Flags().Changed("ceiling") {
				level, err := ceilingFlag(cmd, "ceiling", ceiling)
				if err != nil {
					return err
				}
				in.Ceiling = &level
			}
			if err := in.Validate(); err != nil {
				return err
			}
			conn, ctx, err := g.dial(cmd)
			if err != nil {
				return err
			}
			if dryRun {
				if _, err := conn.Service.GetProjectAccess(ctx, args[0]); err != nil {
					return err
				}
				return g.render(cmd, newPlan("project.grant", args[0],
					map[string]any{"subject": in.Subject, "role": string(in.Role)}))
			}
			grant, err := conn.Service.PutProjectGrant(ctx, args[0], in)
			if err != nil {
				return err
			}
			return g.render(cmd, grant)
		},
		ValidArgsFunction: g.completeGrantArgs,
	}
	cmd.Flags().StringVar(&ceiling, "ceiling", "", "highest task access level the grant reaches, or none to clear it")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "report what would change without writing")
	return cmd
}

func projectUngrantCmd(g *globals) *cobra.Command {
	var dryRun bool
	cmd := &cobra.Command{
		Use:   "ungrant KEY SUBJECT",
		Short: "Remove someone's grant on a project",
		Long: "Remove the grant a person, agent or group (group:NAME) holds on a project. They go back to what " +
			"their tenant role gives them, which on a restricted project is nothing.\n\n" +
			"Exit codes: 2 invalid subject, 3 unknown project, project you cannot see or no such grant, " +
			"5 permission denied.",
		Example: "  tix project ungrant ops bob\n  tix project ungrant ops group:platform",
		Args:    exactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if _, _, err := core.ParseGrantSubject(args[1]); err != nil {
				return err
			}
			conn, ctx, err := g.dial(cmd)
			if err != nil {
				return err
			}
			if dryRun {
				if _, err := conn.Service.GetProjectAccess(ctx, args[0]); err != nil {
					return err
				}
				return g.render(cmd, newPlan("project.ungrant", args[0], map[string]any{"subject": args[1]}))
			}
			if err := conn.Service.RemoveProjectGrant(ctx, args[0], args[1]); err != nil {
				return err
			}
			return g.render(cmd, outcome{Ref: args[0], Status: statusOK})
		},
		ValidArgsFunction: g.completeProjectKeyOnly,
	}
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "report what would change without writing")
	return cmd
}

func projectRestrictCmd(g *globals, restrict bool) *cobra.Command {
	var dryRun bool
	use, short, action := "unrestrict", "Open a project to the whole tenant", "project.unrestrict"
	long := "Open a restricted project to the whole tenant again: everyone gets what their tenant role " +
		"gives them, except where a grant says otherwise."
	if restrict {
		use, short, action = "restrict", "Keep a project to the people granted it", "project.restrict"
		long = "Restrict a project so only tenant admins and the subjects of its grants see it. Everyone " +
			"else finds it missing. Grant people first (tix project grant), or they lose it at once."
	}
	cmd := &cobra.Command{
		Use:   use + " KEY",
		Short: short,
		Long: long + " Running it twice changes nothing.\n\n" +
			"Exit codes: 3 unknown project, or one you cannot see, 5 permission denied.",
		Example: "  tix project " + use + " ops",
		Args:    exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			conn, ctx, err := g.dial(cmd)
			if err != nil {
				return err
			}
			if dryRun {
				if _, err := conn.Service.GetProjectAccess(ctx, args[0]); err != nil {
					return err
				}
				return g.render(cmd, newPlan(action, args[0], nil))
			}
			project, err := conn.Service.SetProjectRestricted(ctx, args[0], core.ProjectRestrictionInput{Restricted: restrict})
			if err != nil {
				return err
			}
			return g.render(cmd, project)
		},
		ValidArgsFunction: g.completeProjectKeyOnly,
	}
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "report what would change without writing")
	return cmd
}
