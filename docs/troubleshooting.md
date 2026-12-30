# Troubleshooting

Errors people meet when they use or host tix, with the exact text, the cause and the fix. `NAME`, `URL` and
similar capitals stand for your own values.

Start with `tix doctor`: it checks the configuration, the target, the schema and the second factor key, and exits
1 when a check fails. `tix whoami` says which server or database a command goes to and who it acts as. The word
after `error:` is the kind of failure; the exit code for each is in [scripting.md](scripting.md#exit-codes).

## Connecting

### No server or database is configured

```text
error: precondition_failed: no server or database is configured, and tix will not create a local database unasked: ...
```

A command without a terminal, such as a script or an agent, found no target. Connect it with
`tix ctx add NAME --server URL --token TOKEN --use`, or run `tix init` for a local database. See
[Where commands go](configuration.md#where-commands-go).

### Tasks you expect are missing

```text
using local database /home/you/.local/share/tix/tix.db (no server configured; run `tix ctx add` to use a server)
```

The command used the database on this machine, not your server. Select the server's context with
`tix ctx use NAME`, or add it as above.

### The server needs a token, or refuses the one it got

| Message | Cause | What to do |
| --- | --- | --- |
| `URL needs an API token and none is configured` | The command reached the server without a token | Store one with `tix ctx add`, or pass `--token` or `TIX_TOKEN` |
| `unauthenticated: invalid credentials` | The token or password was refused. The client is never told why | Find the `auth refused` record in the server log; its `reason` says why. See [Refused authentication](deployment.md#refused-authentication) |

An app password for CalDAV is not an API token. For errors in a calendar client see
[caldav.md](caldav.md#troubleshooting).

### Every MCP tool call fails

```text
tix mcp is not connected to a tix server: set TIX_SERVER_URL and TIX_TOKEN, ...
tix mcp could not reach the tix server at URL when it started: ...
```

`tix mcp` lists its tools even when it cannot connect, and it does not reconnect. Fix the address or the token,
then restart it from the client. In a container, `localhost` is the container itself. See
[Without a server](mcp.md#without-a-server).

## Starting a server

### Refusing to bind a non-loopback address

```text
error: invalid: refusing to bind non-loopback address "0.0.0.0:8080" without tls: configure a certificate and key, or pass the explicit insecure opt-out
```

`tix serve` does not send tokens and cookies over a network in clear text unless you say so. Give it
`--tls-cert` and `--tls-key`, or bind `127.0.0.1` behind a proxy. `--insecure-no-tls` is the opt-out for the web
listener. If the address in the message is the SSH one, see
[the SSH bind guard](deployment.md#the-non-loopback-bind-guard-1).

### Unable to open database file (14)

```text
error: internal: reading journal mode for "/data/tix.db": unable to open database file (14)
```

SQLite cannot create or open the file. With the container image and a bind mount, the directory usually does not
belong to uid 65532. Change its owner, or use a named volume. See
[bind mounts](deployment.md#a-bind-mount-needs-chowning-a-named-volume-does-not).

### The database is on a network filesystem

```text
error: precondition_failed: sqlite database "PATH" is on a NFS, which corrupts a SQLite database rather than merely running it slowly; ...
```

The same message names SMB/CIFS, WebDAV and network FUSE mounts. Move the file to a local disk, or use PostgreSQL.
`--allow-network-fs` overrides the check and accepts the risk. See [scaling.md](scaling.md#sqlite).

### PostgreSQL is unreachable within 15s

```text
error: internal: postgres at "postgres://tix@db/tix" is unreachable within 15s: ...
```

The rest of the line is the driver's own reason. If the database is only slow to start, as in a compose file or a
pod, raise `database.connect_timeout` (`TIX_DATABASE_CONNECT_TIMEOUT`). Otherwise check the address and the
credentials.

### Invalid value for a configuration key

```text
error: invalid: invalid value for "auth.totp_key" from the environment layer (TIX_AUTH_TOTP_KEY)
```

The message names the key, the layer the value came from and the variable that sets it, but not what is wrong with
the value. Compare it with [the table of keys](configuration.md#keys). `auth.totp_key` must be 32 bytes in
base64.

## Signing in and the browser

| Message | Cause | What to do |
| --- | --- | --- |
| `too many sign-in attempts from this address; try again in 3 seconds` | Sign-ins are limited per client address. Behind a proxy tix does not trust, all clients share the proxy's address | Wait. If people who did not try often see it, list the proxy in `server.trusted_proxies`. See [Behind a reverse proxy](deployment.md#behind-a-reverse-proxy) |
| `this form has no csrf token; reload the page and try again` | The browser did not send the form's cookie. With `server.cookie_security: always`, a browser refuses the cookie on a plain `http://` address | Reload. If it stays, open tix over HTTPS or set the key back to `auto` |
| `The live connection keeps failing, so this page asks the server every 15 seconds instead.` | The WebSocket at `/api/v1/events` fails, usually at a proxy that does not forward `Upgrade` and `Connection` | Copy the proxy settings from [Behind a reverse proxy](deployment.md#behind-a-reverse-proxy), the read timeout included |
| `this tenant requires a second factor and this account has none` | The tenant's policy is on and its grace period is over. Tokens minted for that person are refused too | Enrol at `/settings/totp`, or with `tix user totp enrol` on a terminal. See [The tenant policy](second-factor.md#the-tenant-policy) |
| `single sign-on refused: ...` | The provider signed the person in, but tix does not let them into this tenant. The rest of the message says why | For `there is no account for ...`, invite the person or let the provider create accounts with `--auto-create`. See [Linking rules](sso.md#linking-rules) |

### A second factor or single sign-on cannot be set up

```text
no second factor key is configured; set auth.totp_key (TIX_AUTH_TOTP_KEY) to a 32 byte base64 value
single sign-on needs the server's sealing key, auth.totp_key (TIX_AUTH_TOTP_KEY), ...
```

Both features seal their secrets with one key, and the server has none. Generate it with
`openssl rand -base64 32`, set it on the server, restart, and back it up apart from the database. Losing it means
clearing every enrolment. See [The key](second-factor.md#the-key).

### An SSH key is not accepted

| Message | What to do |
| --- | --- |
| ``this key is not enrolled here: ask an operator to enrol it with `tix user key add` `` | Enrol the public key. If it already is, check that the SSH username is a tenant it is enrolled in |
| `this key is enrolled in more than one tenant: connect as one of acme, default` | Use the tenant key as the username: `ssh -p 2222 acme@HOST` |
| `this server does not answer as "HOST", so it signs in no SSH key there` | From `tix login --ssh-key`. Use the address in `server.public_url` or the tenant's own domain; the operator sets that key |

See [Enrolling a key](deployment.md#enrolling-a-key) and
[The username selects the tenant](deployment.md#the-username-selects-the-tenant).

## Working with tasks

| Message | Cause | What to do |
| --- | --- | --- |
| `lease_expired: task "infra-8" is claimed by you; pass the lease_token your claim printed` | Moving a claimed task needs the lease token, also for the actor that claimed it | Pass `--lease-token`, or wait for the lease to end. Somebody with the `task:reclaim` scope can end it with `tix claim reclaim`. See [agents.md](agents.md#why-a-zombie-cannot-write) |
| `conflict: task "infra-8" has moved on since version 3` | Somebody changed the task after you read it | Read it again and repeat the change with the new `version`. See [Optimistic locking](scripting.md#optimistic-locking) |
| `cannot move task "infra-8" from "todo" to "done"; allowed targets are doing, blocked, cancelled` | The workflow has no direct step between the two states | Move through an allowed one, or add `--hops`. See [Reaching a state through another](workflows.md#reaching-a-state-through-another) |

## Webhooks and sync

### Address not allowed

A sync source answers `address not allowed`; a webhook or inbox channel delivery records
`endpoint address is not permitted`. The URL leads to an internal address, such as a loopback or private one, which
tenants may not reach by default. The operator can allow one target in `server.egress_allow`. See
[Allowing an internal target](deployment.md#allowing-an-internal-target).

## Updating

### `tix update` refuses to replace the binary

`this tix at PATH is managed by ...` and `this tix was installed with the Go toolchain` both end with the command
to run instead. `DIR is not writable` means your user may not write the directory of the binary. See
[What it refuses, and why](upgrading.md#what-it-refuses-and-why).
