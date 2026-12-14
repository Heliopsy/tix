# tix

tix is a task tracker shared by people and AI agents. Work is a queue of tasks: you claim the next unblocked
one under a lease, renew the lease while you work, and release the task with its result. A lease you stop
renewing expires and the task goes back to the queue, so a crashed session loses at most the task it held.

This extension gives you two ways in:

- The `tix` command line, which reaches everything. The `tix` skill bundled with this extension
  (`skills/tix/SKILL.md`) is the guide to it: read it before your first tix command. New to tix and
  nothing set up yet: the `tix-getting-started` skill walks the setup.
- The `tix` MCP server (`tix mcp`), one tool per operation of the tix HTTP API.

Both need the `tix` binary on `PATH` (`curl -fsSL https://tix.red/install.sh | sh`) and a server with a token.
The MCP server gets them from the extension's two settings, which Gemini CLI asks for on install. The command
line reads a context saved with `tix ctx add NAME --server URL --token TOKEN --use`. Without a server and token
the MCP tools are listed but every call fails, naming what is missing.

Before writing anything, run `tix whoami` and check it names the server the person expects.
