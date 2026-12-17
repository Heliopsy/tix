// SPDX-License-Identifier: AGPL-3.0-or-later

package cmd

import (
	"github.com/spf13/cobra"

	"github.com/heliopsy/tix/internal/config"
	"github.com/heliopsy/tix/internal/core"
)

func actorLsCmd(g *globals) *cobra.Command {
	var limit int
	var cursor string
	cmd := &cobra.Command{
		Use:     "ls",
		Aliases: []string{"list"},
		Short:   "List the actors of this tenant, agents included",
		Long:    "List this tenant's directory: the people and the agents work can be assigned to.\n\nExit codes: 5 permission denied.",
		Example: "  tix actor ls -o json",
		Args:    noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			size, err := g.pageSize(cmd, limit)
			if err != nil {
				return err
			}
			conn, ctx, err := g.dial(cmd)
			if err != nil {
				return err
			}
			actors, next, err := conn.Service.ListActors(ctx, core.Page{Limit: size, Cursor: cursor})
			if err != nil {
				return err
			}
			if next != "" {
				g.diag(cmd, "more results available; next cursor %s", next)
			}
			return g.render(cmd, actors)
		},
	}
	cmd.Flags().IntVar(&limit, "limit", config.DefaultPageSize, "maximum records to return")
	cmd.Flags().StringVar(&cursor, "cursor", "", "continue from a previous page")
	return cmd
}

func actorCreateCmd(g *globals) *cobra.Command {
	var name string
	cmd := &cobra.Command{
		Use:   "create HANDLE",
		Short: "Create an agent you own",
		Long: "Create an agent: a service account with no sign-in, for a script or an AI agent. You own it, so you " +
			"issue, rotate and revoke its tokens with tix token --actor HANDLE and pair the mobile app as it with " +
			"tix pair --actor HANDLE, never above your own scopes. Its tokens stop when you are disabled or leave, " +
			"and never do more than you may now. A member or an admin may create one; a viewer may not.\n\n" +
			"Exit codes: 2 invalid handle, 4 handle already in use, 5 permission denied.",
		Example: "  tix actor create ci-bot --display-name \"CI bot\"\n" +
			"  tix token create runner --actor ci-bot --scope task:read --scope task:claim",
		Args: exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			in := core.CreateAgentInput{Handle: args[0], DisplayName: name}
			if err := in.Validate(); err != nil {
				return err
			}
			conn, ctx, err := g.dial(cmd)
			if err != nil {
				return err
			}
			agent, err := conn.Service.CreateAgent(ctx, in)
			if err != nil {
				return err
			}
			return g.render(cmd, agent)
		},
	}
	cmd.Flags().StringVar(&name, "display-name", "", "the name shown for the agent")
	return cmd
}

func actorTransferCmd(g *globals) *cobra.Command {
	var owner string
	var none bool
	cmd := &cobra.Command{
		Use:   "transfer HANDLE",
		Short: "Hand an agent to another person, or to the admins",
		Long: "Give an agent to another person of the tenant with --owner, or leave it to the tenant's admins with " +
			"--none. Its tokens answer to the new owner from their next request. Needs token:admin.\n\n" +
			"Exit codes: 2 neither or both of --owner and --none, or an owner who cannot own an agent, " +
			"3 unknown agent or person, 5 permission denied.",
		Example: "  tix actor transfer ci-bot --owner ada\n  tix actor transfer ci-bot --none",
		Args:    exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if none == (owner != "") {
				return core.Invalid("pass exactly one of --owner PERSON and --none")
			}
			conn, ctx, err := g.dial(cmd)
			if err != nil {
				return err
			}
			agent, err := conn.Service.SetAgentOwner(ctx, args[0], core.SetAgentOwnerInput{Owner: owner})
			if err != nil {
				return err
			}
			return g.render(cmd, agent)
		},
	}
	cmd.Flags().StringVar(&owner, "owner", "", "the person who will own the agent, by handle or identifier")
	cmd.Flags().BoolVar(&none, "none", false, "leave the agent to the tenant's admins")
	return cmd
}

// actorRenameCmd builds rename under tix actor and tix user, which run the
// same operation: a person is an actor, and so is an agent.
func actorRenameCmd(g *globals, group string) *cobra.Command {
	return &cobra.Command{
		Use:   "rename OLD NEW",
		Short: "Give a person or an agent a new handle",
		Long: "Give a person or an agent of this tenant a new handle. It keeps its identifier, so its tasks, tokens, " +
			"SSH keys and history follow it; comments that mention the old handle and saved filters that name it " +
			"keep the old text. The handles local, visitor, system and scim, and any starting ext-, are refused, " +
			"and tix's own actors keep theirs. This is how a tenant where a person holds local gets the command " +
			"line without a token back. Needs user:admin.\n\n" +
			"Exit codes: 2 invalid handle or one of tix's own actors, 3 unknown actor, 4 handle already in use, " +
			"5 permission denied.",
		Example: "  tix " + group + " rename local ada\n  tix " + group + " rename ci-bot deploy-bot",
		Args:    exactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			in := core.RenameActorInput{Handle: args[1]}
			if err := in.Validate(); err != nil {
				return err
			}
			conn, ctx, err := g.dial(cmd)
			if err != nil {
				return err
			}
			actor, err := conn.Service.RenameActor(ctx, args[0], in)
			if err != nil {
				return err
			}
			return g.render(cmd, actor)
		},
	}
}
