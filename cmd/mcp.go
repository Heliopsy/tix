// SPDX-License-Identifier: AGPL-3.0-or-later

package cmd

import (
	"errors"
	neturl "net/url"
	"strings"

	"github.com/heliopsy/tix/api"
	"github.com/heliopsy/tix/internal/client"
	"github.com/heliopsy/tix/internal/connect"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/mcp"
	"github.com/heliopsy/tix/internal/version"
	"github.com/spf13/cobra"
)

// mcpOptions are the flags only the mcp command takes.
type mcpOptions struct {
	overlay          string
	allowDestructive bool
	list             bool
}

// newMCPCmd builds the command that serves the API as MCP tools over stdio.
func newMCPCmd(g *globals) *cobra.Command {
	var o mcpOptions
	cmd := &cobra.Command{
		Use:   "mcp",
		Short: "Serve the tix API as MCP tools over stdio",
		Long: "Serve the tix HTTP API to a Model Context Protocol client over standard input and output. " +
			"Every JSON operation of the API is one tool, generated from the OpenAPI document this " +
			"binary carries, and each call is one request to the configured server with the configured token.\n\n" +
			"Destructive tools are left out unless --allow-destructive is given or an overlay enables them, " +
			"and tools whose scope the token lacks are not listed. --list prints every operation and what " +
			"became of it without contacting a server. With no server, no token, or a server it cannot reach, " +
			"it still lists those tools and every call fails naming what is missing. See docs/mcp.md.\n\n" +
			"Exit codes: 2 the overlay is invalid, 5 the server refused the token.",
		Example: "  tix mcp --server https://tix.example.com --token \"$TIX_TOKEN\"\n" +
			"  tix mcp --list\n" +
			"  tix mcp --allow-destructive --overlay ~/.config/tix/mcp.yaml",
		GroupID: "setup",
		Args:    noArgs,
		RunE:    func(cmd *cobra.Command, _ []string) error { return runMCP(cmd, g, o) },
	}
	f := cmd.Flags()
	f.StringVar(&o.overlay, "overlay", "", "overlay file laid over the shipped one")
	f.BoolVar(&o.allowDestructive, "allow-destructive", false, "also offer destructive tools")
	f.BoolVar(&o.list, "list", false, "print every operation and its tool state, then exit")
	return cmd
}

func runMCP(cmd *cobra.Command, g *globals, o mcpOptions) error {
	raw, err := api.JSON()
	if err != nil {
		return core.Internal("reading the embedded openapi document").Wrap(err)
	}
	doc, err := mcp.LoadDocument(raw)
	if err != nil {
		return core.Internal("reading the embedded openapi document").Wrap(err)
	}
	ov, err := mcp.LoadOverlay(o.overlay)
	if err != nil {
		return core.Invalid("%v", err)
	}
	opts := mcp.Options{AllowDestructive: o.allowDestructive}
	if o.list {
		tools, err := mcp.Plan(doc, ov, opts)
		if err != nil {
			return core.Invalid("%v", err)
		}
		return g.render(cmd, mcp.Rows(tools))
	}

	resolved, err := g.resolve()
	if err != nil {
		return err
	}
	target, err := connect.Resolve(resolved, g.overrides())
	if err != nil {
		return err
	}
	if target.Mode != connect.ModeRemote {
		return serveUnconnected(cmd, g, doc, ov, opts, core.Precondition("tix mcp is not connected to a tix server: "+
			"set TIX_SERVER_URL and TIX_TOKEN, pass --server and --token, or select a context that names a server, "+
			"then restart it"))
	}
	g.clientHint = core.ClientHintMCP
	conn, ctx, err := g.dial(cmd)
	if err != nil {
		if cause := unconnected(err, g.credential(), target.URL); cause != nil {
			return serveUnconnected(cmd, g, doc, ov, opts, cause)
		}
		return err
	}
	remote, ok := conn.Service.(*client.Client)
	if !ok {
		return core.Internal("the remote target opened no http client")
	}
	opts.HasScope = func(s string) bool { return mcpHasScope(conn.Actor, core.Scope(s)) }
	tools, err := mcp.Plan(doc, ov, opts)
	if err != nil {
		return core.Invalid("%v", err)
	}
	g.diag(cmd, "tix mcp: %d tools for %s on %s", len(mcp.Exposed(tools)), conn.Actor.Handle, target.URL)
	return mcp.Serve(ctx, mcp.NewServer(tools, remote, version.Version), cmd.InOrStdin(), cmd.OutOrStdout())
}

// unconnected returns why tix mcp serves without a connection, or nil when
// the dial error should stop it: no token was given, or the server could not
// be reached. A token the server refuses stops it, since that is a credential
// somebody has to replace, not one still to be supplied.
func unconnected(err error, token, url string) error {
	var reach *neturl.Error
	switch {
	case strings.TrimSpace(token) == "" && core.IsKind(err, core.KindUnauthenticated):
		return err
	case errors.As(err, &reach):
		return core.Upstream("tix mcp could not reach the tix server at %s when it started: %v; "+
			"check the address, then restart it", url, reach.Err)
	}
	return nil
}

// serveUnconnected serves the tools a listing exposes, planned without a
// token's scopes, each call failing with cause. The tool definitions are the
// OpenAPI document every server hands out without a credential, so listing
// them discloses nothing, and no call reaches a server.
func serveUnconnected(cmd *cobra.Command, g *globals, doc *mcp.Document, ov mcp.Overlay, opts mcp.Options,
	cause error,
) error {
	tools, err := mcp.Plan(doc, ov, opts)
	if err != nil {
		return core.Invalid("%v", err)
	}
	g.diag(cmd, "tix mcp: %d tools listed, every call fails until it is restarted connected: %v",
		len(mcp.Exposed(tools)), cause)
	return mcp.Serve(cmd.Context(), mcp.NewServer(tools, mcp.Unavailable(cause), version.Version),
		cmd.InOrStdin(), cmd.OutOrStdout())
}

// mcpHasScope decides whether a tool needing scope is offered. A global admin
// tool needs the token to name global:admin and the server to have said, in
// its answer to whoami, that the actor is a global admin right now; anything
// short of both would offer a tool every call to which is refused.
func mcpHasScope(actor *core.Actor, scope core.Scope) bool {
	if scope == core.ScopeGlobalAdmin && !actor.GlobalAdmin {
		return false
	}
	return actor.HasScope(scope)
}

func init() { builders = append(builders, newMCPCmd) }
