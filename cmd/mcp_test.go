// SPDX-License-Identifier: AGPL-3.0-or-later

package cmd

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/heliopsy/tix/internal/core"
)

func mcpStates(t *testing.T, out string) map[string]string {
	t.Helper()
	var rows []struct {
		Tool  string `json:"tool"`
		State string `json:"state"`
	}
	if err := json.Unmarshal([]byte(out), &rows); err != nil {
		t.Fatalf("tix mcp --list -o json: %v\n%s", err, out)
	}
	states := map[string]string{}
	for _, r := range rows {
		states[r.Tool] = r.State
	}
	return states
}

func TestMCPListDescribesThePlanWithoutAServer(t *testing.T) {
	c := newCLI(t)
	off := mcpStates(t, c.mustRun("mcp", "--list", "-o", "json").out)
	on := mcpStates(t, c.mustRun("mcp", "--list", "--allow-destructive", "-o", "json").out)
	for tool, want := range map[string][2]string{
		"task_create":   {"exposed", "exposed"},
		"task_delete":   {"destructive", "exposed"},
		"session_login": {"hidden", "hidden"},
	} {
		if off[tool] != want[0] || on[tool] != want[1] {
			t.Errorf("%s is %q, and %q with --allow-destructive; want %q and %q", tool, off[tool], on[tool], want[0], want[1])
		}
	}
	if _, err := os.Stat(c.dbPath()); !os.IsNotExist(err) {
		t.Errorf("tix mcp --list touched the zero-config store: %v", err)
	}
}

func TestMCPRefusesWhatItCannotServe(t *testing.T) {
	c := newCLI(t)
	bad := filepath.Join(c.home, "overlay.yaml")
	if err := os.WriteFile(bad, []byte("operations:\n  task.nope: {hide: true, reason: x}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := c.run("mcp", "--list", "--overlay", bad); got.code != core.ExitUsage || !strings.Contains(got.err, "task.nope") {
		t.Errorf("tix mcp with an overlay naming no operation exited %d: %s", got.code, got.err)
	}
}

// TestMCPServesTheAPIOverStdio drives the real command end to end: a JSON-RPC
// session on standard input against a running `tix serve` on a scratch store.
func TestMCPServesTheAPIOverStdio(t *testing.T) {
	c := newCLI(t)
	c.mustRun("task", "add", "write the mcp docs")
	var created struct {
		Token string `json:"token"`
	}
	out := c.mustRun("token", "create", "mcp", "--scope", "task:read", "-o", "json").out
	if err := json.Unmarshal([]byte(out), &created); err != nil {
		t.Fatalf("token create: %v (%s)", err, out)
	}
	addr := freePort(t)
	done := make(chan result, 1)
	go func() { done <- c.run("serve", "--listen", addr) }()
	waitFor(t, "http://"+addr+"/healthz")
	defer stopServe(t, done)

	session := []string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"t","version":"1"}}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"task_list","arguments":{}}}`,
	}
	replies := c.mcpSession(t, session, "--server", "http://"+addr, "--token", created.Token)
	tools := string(replies[2])
	if !strings.Contains(tools, `"name":"task_list"`) || strings.Contains(tools, `"name":"task_create"`) {
		t.Errorf("a task:read token was offered the wrong tools: %s", tools)
	}
	if call := string(replies[3]); !strings.Contains(call, "write the mcp docs") || strings.Contains(call, `"isError":true`) {
		t.Errorf("task_list over stdio answered %s", call)
	}
}

// mcpSession runs tix mcp and sends session one line at a time, waiting for
// the reply to each request before sending the next, as a client does: the
// server answers concurrently, so a burst can be answered out of order or
// reach tools/list before initialize has finished.
func (c *cli) mcpSession(t *testing.T, session []string, args ...string) map[float64]json.RawMessage {
	t.Helper()
	stdin, feed := io.Pipe()
	replies, writer := io.Pipe()
	done := make(chan int, 1)
	var errb bytes.Buffer
	go func() {
		done <- Run(append([]string{"mcp"}, args...), stdin, writer, &errb, c.environ(), c.home)
		_ = writer.Close()
	}()

	got := map[float64]json.RawMessage{}
	scanner := bufio.NewScanner(replies)
	scanner.Buffer(nil, 1<<22)
	for _, line := range session {
		var req struct {
			ID *float64 `json:"id"`
		}
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			t.Fatalf("session line %q: %v", line, err)
		}
		if _, err := io.WriteString(feed, line+"\n"); err != nil {
			t.Fatalf("writing to tix mcp: %v (%s)", err, errb.String())
		}
		if req.ID == nil {
			continue
		}
		for got[*req.ID] == nil {
			if !scanner.Scan() {
				t.Fatalf("tix mcp closed its output before answering request %v: %s", *req.ID, errb.String())
			}
			var msg struct {
				ID     float64         `json:"id"`
				Result json.RawMessage `json:"result"`
				Error  json.RawMessage `json:"error"`
			}
			if err := json.Unmarshal(scanner.Bytes(), &msg); err != nil {
				t.Fatalf("tix mcp wrote a line that is not JSON-RPC: %q", scanner.Text())
			}
			if msg.Error != nil {
				t.Fatalf("tix mcp answered request %v with an error: %s", msg.ID, msg.Error)
			}
			got[msg.ID] = msg.Result
		}
	}
	_ = feed.Close()
	go func() { _, _ = io.Copy(io.Discard, replies) }()
	if code := <-done; code != core.ExitOK {
		t.Fatalf("tix mcp exited %d: %s", code, errb.String())
	}
	return got
}

func TestMCPOffersGlobalAdminToolsOnlyToAGlobalAdmin(t *testing.T) {
	named := []core.Scope{core.ScopeAll, core.ScopeGlobalAdmin}
	tests := []struct {
		name  string
		actor *core.Actor
		want  bool
	}{
		{"names the scope and is one", &core.Actor{Scopes: named, GlobalAdmin: true}, true},
		{"names the scope and is not one", &core.Actor{Scopes: named}, false},
		{"is one but the token holds only *", &core.Actor{Scopes: []core.Scope{core.ScopeAll}, GlobalAdmin: true}, false},
	}
	for _, tc := range tests {
		if got := mcpHasScope(tc.actor, core.ScopeGlobalAdmin); got != tc.want {
			t.Errorf("%s: offered = %v, want %v", tc.name, got, tc.want)
		}
	}
	if !mcpHasScope(&core.Actor{Scopes: []core.Scope{core.ScopeAll}}, core.ScopeTenantAdmin) {
		t.Error("an ordinary scope stopped being offered")
	}
}

// mcpClient starts tix mcp in environ and connects the SDK's MCP client to
// its standard input and output, as an editor does. stop closes the session
// and returns the exit code and standard error.
func (c *cli) mcpClient(t *testing.T, environ []string, args ...string) (*sdk.ClientSession, func() (int, string)) {
	t.Helper()
	stdin, feed := io.Pipe()
	replies, writer := io.Pipe()
	done := make(chan int, 1)
	var errb bytes.Buffer
	go func() {
		done <- Run(append([]string{"mcp"}, args...), stdin, writer, &errb, environ, c.home)
		_ = writer.Close()
		_ = stdin.Close()
	}()
	cs, err := sdk.NewClient(&sdk.Implementation{Name: "test", Version: "1"}, nil).
		Connect(context.Background(), &sdk.IOTransport{Reader: replies, Writer: feed}, nil)
	if err != nil {
		_ = feed.Close()
		t.Fatalf("initializing tix mcp: %v (exit %d: %s)", err, <-done, errb.String())
	}
	return cs, func() (int, string) {
		_ = cs.Close()
		return <-done, errb.String()
	}
}

// mcpToolsAndFirstCall lists the session's tools and calls task_list once.
func mcpToolsAndFirstCall(t *testing.T, cs *sdk.ClientSession) ([]string, *sdk.CallToolResult) {
	t.Helper()
	var names []string
	for tool, err := range cs.Tools(context.Background(), nil) {
		if err != nil {
			t.Fatalf("tools/list: %v", err)
		}
		names = append(names, tool.Name)
	}
	res, err := cs.CallTool(context.Background(), &sdk.CallToolParams{Name: "task_list", Arguments: map[string]any{}})
	if err != nil {
		t.Fatalf("tools/call task_list: %v", err)
	}
	return names, res
}

// TestMCPListsItsToolsWithoutAConnection is what a registry does to a server
// it has never been configured for: initialize and list the tools. The list
// is the one --list calls exposed, and every call fails naming what is
// missing, without a request to anything or a store opened.
func TestMCPListsItsToolsWithoutAConnection(t *testing.T) {
	missing := freePort(t)
	tests := []struct {
		name    string
		environ func(c *cli) []string
		args    []string
		code    core.Kind
		says    string
	}{
		{"nothing configured", func(c *cli) []string { return c.bare() }, nil,
			core.KindPrecondition, "TIX_SERVER_URL"},
		{"a local database selected", func(c *cli) []string { return c.environ() }, nil,
			core.KindPrecondition, "TIX_SERVER_URL"},
		{"a server nobody answers at", func(c *cli) []string { return c.bare() }, []string{"--server", "http://" + missing, "--token", "tix_synthetic"},
			core.KindUpstream, missing},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := newCLI(t)
			want := mcpStates(t, c.mustRun("mcp", "--list", "-o", "json").out)
			cs, stop := c.mcpClient(t, tc.environ(c), tc.args...)
			names, res := mcpToolsAndFirstCall(t, cs)
			if code, stderr := stop(); code != core.ExitOK {
				t.Fatalf("tix mcp exited %d: %s", code, stderr)
			}
			var exposed []string
			for tool, state := range want {
				if state == "exposed" {
					exposed = append(exposed, tool)
				}
			}
			slices.Sort(exposed)
			slices.Sort(names)
			if !slices.Equal(names, exposed) || !slices.Contains(names, "task_create") || slices.Contains(names, "task_delete") {
				t.Errorf("listed %d tools, want the %d --list exposes, task_create without task_delete", len(names), len(exposed))
			}
			text := res.Content[0].(*sdk.TextContent).Text
			if !res.IsError || !strings.Contains(text, `"code":"`+string(tc.code)+`"`) || !strings.Contains(text, tc.says) {
				t.Errorf("task_list answered %s, want a %s tool error naming %s", text, tc.code, tc.says)
			}
			if _, err := os.Stat(c.dbPath()); !os.IsNotExist(err) {
				t.Errorf("tix mcp opened the zero-config store: %v", err)
			}
		})
	}
}

// TestMCPWithoutATokenListsAndAsksForOne starts tix mcp against a running
// server with no token: it lists its tools, and each call is refused naming
// the command that stores a token, while a token the server refuses still
// stops it at startup.
func TestMCPWithoutATokenListsAndAsksForOne(t *testing.T) {
	c := newCLI(t)
	c.mustRun("task", "add", "a task nobody may read")
	addr := freePort(t)
	done := make(chan result, 1)
	go func() { done <- c.run("serve", "--listen", addr) }()
	waitFor(t, "http://"+addr+"/healthz")
	defer stopServe(t, done)

	cs, stop := c.mcpClient(t, c.bare(), "--server", "http://"+addr)
	names, res := mcpToolsAndFirstCall(t, cs)
	if code, stderr := stop(); code != core.ExitOK {
		t.Fatalf("tix mcp without a token exited %d: %s", code, stderr)
	}
	text := res.Content[0].(*sdk.TextContent).Text
	if !slices.Contains(names, "task_list") || !res.IsError ||
		!strings.Contains(text, `"code":"unauthenticated"`) || !strings.Contains(text, "tix ctx add") ||
		strings.Contains(text, "a task nobody may read") {
		t.Errorf("without a token task_list answered %s from %d tools", text, len(names))
	}

	if got := c.run("mcp", "--server", "http://"+addr, "--token", "tix_synthetic_refused"); got.code != core.ExitPermission {
		t.Errorf("tix mcp with a refused token exited %d, want %d: %s", got.code, core.ExitPermission, got.err)
	}
}
