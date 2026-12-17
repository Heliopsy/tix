# Deployment

`tix serve` runs the HTTP API, the WebSocket event stream and the web UI from one process, over the database it
was pointed at.

```sh
tix serve --listen 127.0.0.1:8080
```

A CLI on the same machine can keep talking to the database directly at the same time. Both paths run the same
service code, so a direct write is visible to a subscriber on the server immediately.

## Flags

| Flag | Default | Effect |
| --- | --- | --- |
| `--listen` | `127.0.0.1:8080` | address to bind |
| `--tls-cert, --tls-key` | (none) | serve HTTPS |
| `--insecure-no-tls` | off | allow a non-loopback bind without TLS |
| `--max-body-bytes` | 1 MiB | request body cap, except a task import, which `server.max_import_bytes` caps (32 MiB), and an artifact upload, which takes room for `artifacts.max_bytes` |
| `--artifact-max-bytes` | 1 MiB | largest artifact blob, `artifacts.max_bytes`; a tenant may only lower it |
| `--session-ttl` | 12h | how long a sign-in lasts, renewed by each use, `session.ttl`; a tenant may only shorten it |
| `--session-max-lifetime` | 720h (30d) | how long after sign-in use can keep a session alive, `session.max_lifetime`; 0 turns renewal off |
| `--session-remember-max-lifetime` | 2160h (90d) | the same for Keep me signed in, `session.remember_max_lifetime` |
| `--session-idle-timeout` | 0 (off) | end sessions unused this long, `session.idle_timeout` |
| `--session-remember-ttl` | 720h (30d) | how long Keep me signed in lasts, `session.remember_ttl`; 0 stops offering it |
| `--signup` | `off` | let people create their own accounts, `off`, `open` or `domains`, `auth.signup.mode`; see [Self-service sign-up](#self-service-sign-up) |
| `--signup-tenant` | (none) | the one tenant sign-up accounts join, `auth.signup.tenant`; required when sign-up is on |
| `--signup-role` | `viewer` | the role sign-up accounts get, `viewer` or `member`, `auth.signup.role` |
| `--signup-domains` | (none) | the address domains `--signup domains` accepts, `auth.signup.domains` |
| `--artifact-allowed-types` | images, PDF, text, data, archives | media types an artifact blob may carry, `artifacts.allowed_types` |
| `--request-timeout` | 30s | per-request timeout |
| `--shutdown-timeout` | | how long shutdown waits for in-flight requests |
| `--sweep-interval` | `1m` | how often expired leases are swept |
| `--no-lease-sweeper` | off | disable the sweeper |
| `--prune-interval` | `1h` | how often retention pruning runs |
| `--no-retention-pruner` | off | disable the pruner |
| `--no-webhook-dispatcher` | off | disable the dispatcher, leaving queued deliveries for another drainer |
| `--no-registry` | off | do not register this process, which hides it from `tix status` |
| `--heartbeat-interval` | `30s` | how often this process refreshes its registration |

`--heartbeat-interval` moves the reading as well as the writing. The process records the cadence on its
own row, and a reader calls a server gone after three of *that* interval, so a slower beat widens the
window rather than putting the server permanently in doubt. A row written by a server from before this
was recorded is judged against the 30-second default.

`--listen` also reads from `server.listen` / `TIX_SERVER_LISTEN`. A flag nobody typed is not a layer: it
leaves the configured address alone even though the flag declares `127.0.0.1:8080` of its own, so a
deployment that only has an environment to configure needs no command line for the bind address.

The four `--ssh-*` flags belong to the same command and are listed with the listener they turn on, under
[Both listeners in one process](#both-listeners-in-one-process). Together the two tables are every flag
`tix serve` registers, and a test asserts it.

Three settings that shape how the server is reached have no flag and are set from configuration only:
`server.trusted_proxies` / `TIX_SERVER_TRUSTED_PROXIES`, `server.cookie_security` /
`TIX_SERVER_COOKIE_SECURITY` and `server.public_url` / `TIX_SERVER_PUBLIC_URL`. See
[configuration.md](configuration.md).

The `--log-*` flags are global rather than serve's own, so they are not in the table above. See
[Logs](#logs).

## Logs

`tix serve` logs to stderr in text at `info`, which is what a supervisor collects and what `journalctl -u tix`
shows. Nothing needs configuring for that.

Every HTTP request gets one `request` record at `info` with `request_id`, `method`, `path`, `status`,
`duration_ms`, `tenant`, the identifier of the tenant the request was served in, `client_ip` and
`user_agent`. `client_ip` is the peer's address, or the address an `X-Forwarded-For` header names when the
peer is one of `server.trusted_proxies`, exactly as rate limits and the activity log resolve it. `user_agent`
is cut at 160 bytes, and empty when the client sent none. A request whose credential was refused also carries
`auth_reason`; see [Refused authentication](#refused-authentication). `tenant` is empty only for a
request answered before a tenant was resolved, such as one refused for naming a tenant its host does not serve,
or on a path that belongs to no tenant, such as `/healthz`. A request the client abandoned before it was
answered, such as a long poll from a phone that dropped off the network, is recorded with status `499` and
`note="client closed request"`, as nginx does. The client never sees that status, and it is not a server error:
alert on `5xx`, not on `499`. A request that ran past `--request-timeout` is still a `504`.

The connection a request arrives on is held to twice `--request-timeout`: a body that stops arriving, or a
client that stops reading the answer, loses the connection then rather than holding it open. A kept-alive
connection with no request on it is closed after two minutes. The event stream (`/api/v1/events`) is exempt
from both, since it is meant to stay open.

### Refused authentication

A refused credential reads `invalid credentials` to the client whatever the cause, so that a stranger learns
nothing from it. The cause goes to the log instead, as one `auth refused` record at `warn` beside the request
line (one line in the log, wrapped here):

```text
level=WARN msg="auth refused" request_id=01JD4M3K8Q2V7 method=GET path=/api/v1/projects status=401
  reason=token_expired tenant=01HZX0TENANT client_ip=192.168.1.40 user_agent="" via=api
  token_id=01J9Y2TOKEN token_name=nas-backup
```

| Field | Carries |
| --- | --- |
| `request_id` | The `X-Request-Id` the client received, to find the request line |
| `method`, `path`, `status`, `tenant` | As on the request line |
| `reason` | Why, one of the codes below |
| `client_ip`, `user_agent` | As on the request line |
| `via` | `api`, `cli`, `mcp`, `web` or `scim`, from the path and the `X-Tix-Client` header |
| `token_id`, `token_name` | The stored token, once one was found |
| `token_ref` | `t-` and 16 hex for a well formed token that matched nothing |
| `session` | The `s-` session reference the activity log names a browser session by |
| `fingerprint` | The SSH key's fingerprint, for an SSH sign-in |
| `suppressed` | How many records for this client, reason and token were held back since the last one |

No field carries the token, the cookie, the password or a stored hash. `token_ref` is a digest of the stored
hash under a label of its own, so it groups attempts with one token without being something a lookup accepts.
A value that is not a token's shape gets no reference at all, since it may be a password pasted into the wrong
place; `client_ip` groups those.

The record is written at most once a minute for one `client_ip`, `reason` and `token_id`, counting an IPv6
address by its `/64`; the next one carries `suppressed`. A client that stops instead gets one `auth refusals held
back` record at `warn` within the next minute or at shutdown, with `client_ip` (the `/64` for IPv6), `reason`,
`token_id` and `suppressed`, so no count is lost. Once 4096 clients are being counted, any further one shares a
single record a minute, reported with `overflow=true`, rather than pushing out a client already counted. Nothing
is written to the database for a failed attempt.

Without `server.trusted_proxies` behind a proxy, `client_ip` is the proxy's address, so every client behind it
shares one key and one record a minute.

| Reason | Status | Meaning |
| --- | --- | --- |
| `no_credentials` | 401 | A request under `/api/v1` or `/scim/v2` presented nothing |
| `unsupported_scheme` | 401 | The `Authorization` header is not `Bearer` |
| `malformed_token` | 401 | The bearer value is empty or not the shape of a `tix_pat_` token |
| `unknown_token` | 401 | A well formed token no token in this tenant matches, including another tenant's |
| `token_expired` | 401 | The token is past its expiry |
| `token_revoked` | 401 | The token was revoked, or rotated and its grace window is over |
| `actor_disabled` | 401 | The token's or session's actor or account is disabled |
| `scim_only` | 403 | A `scim:provision` token used outside `/scim/v2` |
| `caldav_only` | 403 | An app password (a `caldav` token) used outside `/dav/` |
| `dav_password_required` | 401 | A request under `/dav/` that presented anything but an app password over Basic: an account password, a session cookie, a bearer header or another API token. No password hash is computed for it |
| `dav_user_mismatch` | 401 | An app password presented with a Basic username other than its owner's sign-in email or handle |
| `wrong_tenant` | 401 | A credential of another tenant than the one this shared host resolved |
| `unknown_session` | any | A session cookie no session matches; a signed out session is deleted, so it reads the same |
| `session_expired` | any | The session is past its expiry |
| `session_idle` | any | The session went unused for longer than its idle timeout |
| `session_invalid` | any | The session's stored role is not one tix knows |
| `bad_password` | 401 | The account exists and is usable here, the password did not match |
| `unknown_account` | 401 | No usable account: none, disabled, not a member, or without a password |
| `signup_address_taken` | 200 | A sign-up for an address an account already holds; the person got the usual answer and nothing was written |
| `signin_expired` | 401 | The second-factor step came with an expired or unreadable sign-in ticket |
| `totp_invalid` | 401 | The second-factor code did not verify |
| `totp_locked` | 401 | A code arrived while verification is locked after repeated failures |
| `sso_code_invalid` | 401 | An app's single sign-on code is unknown, used or expired, or its verifier did not match |
| `pairing_code_invalid` | 401 | A mobile app pairing code is unknown, used or expired, or names someone no longer able to sign in |
| `scope_denied` | 403 | The caller's scopes or role do not cover the action |
| `project_denied` | 403 | A project-pinned token reached outside its project |
| `require_claim` | 403 | A `require_claim` token changed a task it holds no claim on |
| `second_factor_required` | 403 | The tenant requires a second factor and the caller has none |
| `ssh_unknown_key` | ssh | The key is enrolled nowhere |
| `ssh_wrong_tenant` | ssh | The username names no tenant, or one this key is not enrolled in |
| `ssh_ambiguous_key` | ssh | The key is enrolled in several tenants and the username chose none |
| `ssh_no_actor` | ssh | The key's actor is gone or holds an unknown role |
| `ssh_key_revoked` | 401 | An SSH sign-in to the API with a revoked key |
| `ssh_agent_key` | 401 | An SSH sign-in to the API with a key enrolled for an agent |
| `ssh_second_factor` | ssh | The SSH session did not prove its second factor |
| `ssh_rate_limited` | ssh | The source is over the SSH connection rate limit |
| `ssh_capacity` | ssh | The listener or the key is at its concurrency cap |

A session refusal on a browser page is logged whatever the page answers, since the browser is sent to sign in
rather than given a `401`. A refusal by the policy, the `403` reasons, is logged only when the request was
answered `403`: a page that asks for something optional and goes on without it is not a refusal.

The SSH listener writes its own `refusing an ssh session` records, with `reason`, `fingerprint` and `source`,
which honours the PROXY protocol. Its per-source rate limit already bounds them, so they are not held back.

To trace a client that keeps being refused:

1. Find its records: `journalctl -u tix | grep 'msg="auth refused"' | grep client_ip=192.168.1.40`, or with
   `--log-format json`, `jq 'select(.msg=="auth refused" and .client_ip=="192.168.1.40")'`.
2. `reason` says what to fix. `token_expired` and `token_revoked` come with `token_id` and `token_name`, which
   `tix token list` shows, so you know which credential the client holds. `unknown_token` with one `token_ref`
   is one stale value retried; many refs from one address is a client guessing.
3. An empty `user_agent` with `via=api` is a script or a client that sets no agent, rather than the CLI or MCP.
4. Behind a proxy, `client_ip` is the proxy's address until the proxy is listed in `server.trusted_proxies`.

Point `log.output` at a path instead and tix owns that file, so tix bounds it:

```sh
tix serve --db /var/lib/tix/tix.db \
  --log-output /var/log/tix/tix.log --log-format json
```

```ini
Environment=TIX_LOG_OUTPUT=/var/log/tix/tix.log
Environment=TIX_LOG_FORMAT=json
```

The file is rotated once the next record would carry it past `log.file.max_size_mb`, and the archives are capped
by `log.file.max_backups` and `log.file.max_age`. The defaults, 100 MiB and seven archives kept for a week, bound
the worst case at 800 MiB, which is the number to check against the volume you are writing to. Raise them on a
busy server; lower them on a small one. Setting a bound to `0` drops it, and setting both to `0` keeps every
archive forever, which on an unattended box is how the disk fills.

Rotation happens inside the process. Do not also point logrotate at the file: tix keeps its own descriptor and
would go on writing to a file logrotate has renamed, and there is no signal to tell it otherwise. If your fleet
rotates centrally, leave `log.output` on `stderr` and let the supervisor collect the stream, which is what the
default is for.

The directory is created if missing and the file is written `0600`. A path tix cannot open is refused at startup,
not at the first record, so the unit fails to start instead of running and logging nothing. Under
`ProtectSystem=strict`, add the log directory to `ReadWritePaths`.

The `--log-*` flags apply to every command, not only to `serve`, because the destination is a property of the
process. Only a command that builds a logger opens the file, which today is `tix serve` and `tix ssh`.

## The non-loopback bind guard

Binding anything other than loopback without TLS is refused:

```console
$ tix serve --listen 0.0.0.0:8080
error: invalid: refusing to bind non-loopback address "0.0.0.0:8080" without tls: configure a certificate and key,
or pass the explicit insecure opt-out
```

That is exit 2, before the socket is opened. Bearer tokens and session cookies do not survive a plaintext hop,
and getting it wrong fails silently.

Three ways forward, in order of preference:

**Terminate TLS in tix.**

```sh
tix serve --listen 0.0.0.0:8443 --tls-cert /etc/tix/tls.crt --tls-key /etc/tix/tls.key
```

**Keep tix on loopback and put a proxy in front.** The guard does not fire, because the bind is still loopback:

```sh
tix serve --listen 127.0.0.1:8080
```

**Opt out explicitly.** `--insecure-no-tls` allows the bind and logs a warning on every start. Use it only where
the network itself is the boundary, such as a pod whose port is reachable only from a sidecar.

## Behind a reverse proxy

Preserve the `Host` header. The tenant is resolved from it, so a proxy that rewrites `Host` sends every request
to the default tenant regardless of which hostname the client asked for. See [tenancy.md](tenancy.md).

List the proxy in `server.trusted_proxies`. Without it tix reads neither `X-Forwarded-Proto` nor
`X-Forwarded-For`, because any client can send them: a forged `X-Forwarded-Proto: https` would otherwise be
enough to change how cookies are issued, and a forged `X-Forwarded-For` would be enough to wear somebody else's
address. With the proxy listed, the client's scheme and address are taken from those headers when, and only
when, the connection came from that proxy.

```sh
TIX_SERVER_TRUSTED_PROXIES=127.0.0.1,::1 tix serve --listen 127.0.0.1:8080
```

```yaml
server:
  trusted_proxies: [127.0.0.1, "::1"]
```

This is what puts `Secure` on the session cookie in this deployment. tix terminates no TLS here, so it holds no
certificate, and the flag follows the scheme the client used rather than the scheme of the hop to the proxy. Set
`server.cookie_security` to `always` or `never` to override the derivation; see
[configuration.md](configuration.md).

A proxy that sends `X-Forwarded-Proto: https` but is not listed is the misconfiguration that leaves the cookie
without `Secure`, and the first such request is logged once at warn level: `a peer outside
server.trusted_proxies reports https, so session cookies are not marked Secure`, with the peer's address.

Set `server.public_url` to the address the proxy answers as. A request carries the host the proxy forwards,
which is right for a page, but nothing outside a request knows the address: without the key an SSH session
cannot run `tix task link`, the API's tasks carry no `web_url` and a notification channel message for a
tenant without a domain carries no link. A request on an internal name, such as a health check or a
colleague on the backend port, also builds its links under the key rather than under the name it used.
`tix login --ssh-key` needs it too on a host no tenant claims: an SSH key sign-in is answered only at the
host of `server.public_url`, a tenant's own domain or a loopback name, so a server cannot be made to issue a
challenge under somebody else's name.

Sign-in attempts are throttled per client address, as resolved through `server.trusted_proxies`: a burst of
20, then one every 3 seconds, across `POST /api/v1/auth/login`, `POST /api/v1/auth/ssh/verify`, an invite
link's `POST /api/v1/auth/invites/TOKEN` and the browser's `POST /login` and `POST /invite/TOKEN`. Past it the
answer is 429 with `Retry-After`, reason `sign_in_throttled`. Behind a proxy that is not listed every client
shares the proxy's address, and so one allowance.

```sh
TIX_SERVER_PUBLIC_URL=https://tix.example.com \
TIX_SERVER_TRUSTED_PROXIES=127.0.0.1,::1 tix serve --listen 127.0.0.1:8080
```

nginx:

```nginx
server {
  listen 443 ssl;
  server_name tix.example.com;

  ssl_certificate     /etc/letsencrypt/live/tix.example.com/fullchain.pem;
  ssl_certificate_key /etc/letsencrypt/live/tix.example.com/privkey.pem;

  location / {
    proxy_pass http://127.0.0.1:8080;
    proxy_set_header Host              $host;
    proxy_set_header X-Forwarded-Proto $scheme;
    proxy_set_header X-Forwarded-For   $proxy_add_x_forwarded_for;

    # the event stream is a long-lived WebSocket
    proxy_http_version 1.1;
    proxy_set_header Upgrade    $http_upgrade;
    proxy_set_header Connection "upgrade";
    proxy_read_timeout 3600s;
  }
}
```

Caddy:

```caddyfile
tix.example.com {
  reverse_proxy 127.0.0.1:8080
}
```

Two things break the event stream if you get them wrong: a proxy that does not forward `Upgrade` and
`Connection`, and a read timeout shorter than the quiet period between events. The server pings every 30 seconds,
so a read timeout above a minute is enough.

## Health checks

| Route | Use |
| --- | --- |
| `GET /healthz` | liveness; the process is up |
| `GET /readyz` | readiness; the database answers and migrations are applied |

Neither needs a credential.

## Background workers

The server runs three tickers:

- the **server registrar**, which writes this process's row in the installation's server registry when it
  starts and refreshes it every 30 seconds while it runs. That registration is what `tix status` counts, so a
  server with `--no-registry` is up and invisible. It is cheap by design: a heartbeat moves one column and
  writes no audit entry and no event, because process liveness belongs to no tenant and there is no tenant's
  history to put it in.
- the **lease sweeper**, which expires leases past their deadline and reverts their tasks where the workflow says
  to. Without it, a task held by a dead worker stays held. Disable it only if something else runs
  `tix claim sweep`.
- the **retention pruner**, which removes events, audit entries and webhook deliveries past
  `retention.events`, `retention.audit` and `retention.webhook_deliveries`. Those keys are the defaults for a
  tenant that has set no policy of its own; `tix retention set` overrides them per tenant. Disable the worker
  only if something else runs `tix prune`.

Run exactly one process with the sweeper and the pruner enabled against a given database. The registrar is
the exception: it is meant to run in every process.

### What a stop leaves behind

A shutdown the server runs itself removes its own row, so a planned stop leaves nothing. Anything else leaves
the row: a crash, a `SIGKILL`, a power cut, a partitioned network.

That asymmetry is deliberate. A reader decides for itself whether a server is heartbeating, by comparing
`last_seen` to its own clock, and calls it gone after three missed beats. No cleanup job has to have run for
that to be right, which is the same rule lease expiry follows. So a server that died is reported as
`NOT HEARTBEATING` rather than quietly dropping out of a list that just got shorter, and an operator looking
for the second server is told it is gone.

Rows nobody has seen for a week are deleted by the next server to register, so an installation that restarts
often does not accumulate them. Nothing you read depends on that having happened.

## Password hashing memory

Every password sign-in, password change, new account with a password and accepted invite runs one argon2id
derivation, and each derivation holds its memory parameter in one allocation for the time it runs. That cost
times the number running at once is a peak of its own on top of what the server otherwise holds. At the
default of m=64 MiB, t=3, p=4:

| Slots | Hashing peak |
| --- | --- |
| 1 | 64 MiB |
| 2 | 128 MiB |
| 3 | 192 MiB |
| 4 | 256 MiB |

`tix serve` caps how many run at once (`auth.max_concurrent_hashes`). Left at `0`, the cap is a quarter of the
Go runtime's soft memory limit (`GOMEMLIMIT`, or the one tix derives from the container's limit) divided by the
per-hash memory, at least 1 and at most the number of cores; without a soft limit it is 2. At 64 MiB and 85% of
the container's limit that is 1 slot on 256 MiB and 512 MiB pods, 3 on 1 GiB and 6 on 2 GiB. Sign-ins past the
cap queue for up to ten seconds, or until their request ends, and are then refused with `precondition_failed`
and `reason: password_hashing_busy`. Nobody is let in without the check.

Size the container for the idle server plus 64 MiB times the cap. A 256 MiB pod with one slot has its idle
server, about 100 MiB with a modest dataset, plus 64 MiB for one sign-in at a time; give it more if sign-ins
queue, or set `auth.max_concurrent_hashes` once you have measured with `just load`.

In earlier releases the first sign-in after a start also minted the hash it compares unknown addresses against,
so it derived twice. That hash is now made without deriving, and still costs a real derivation to check against,
so an address nobody holds still takes as long as a wrong password.

### Why the cost was kept

OWASP's password storage guidance lists argon2id configurations of equal strength, from m=46 MiB t=1 p=1 to
m=7 MiB t=5 p=1, with m=19 MiB t=2 p=1 as the minimum. The default of 64 MiB with three passes is about four
times the work per guess of the first of those. The out-of-memory kills came from how many hashes ran at once,
not from the cost of one, so the fix bounds concurrency and leaves the cost of a stolen hash where it was. A
cheaper default would have weakened every hash in every database to save memory a cap already saves.

An operator on a very small server can lower the cost for new hashes with `auth.argon2_memory_kib`,
`auth.argon2_time` and `auth.argon2_threads`, for example m=46 MiB t=1 (`47104` and `1`) or m=19 MiB t=2
(`19456` and `2`), and should raise `auth.max_concurrent_hashes` only with memory to match. A setting below
every OWASP configuration is refused at start-up. Stored hashes are never rehashed down: a hash weaker than the
setting is upgraded on its owner's next sign-in, and a stronger one is kept. See
[configuration.md](configuration.md#password-hashing).

## Outbound requests to tenant urls

Four things make the server send a request to a url a tenant administrator chose: webhook endpoints, inbox
channels, external sync sources (Jira and OpenProject), and single sign-on providers (discovery, the key set, the
token endpoint, the GitHub API and SAML IdP metadata; see [sso.md](sso.md)). A tenant administrator is a
lower-privilege party than whoever runs the server, and the request leaves from inside your network, so the url
is untrusted input rather than configuration. A sync run in particular imports what it reads into tasks the
tenant can see.

All of them go through one egress guard (`internal/egress`). By default it refuses a destination that resolves to:

- loopback, including `localhost`, `127.0.0.0/8` and `::1`
- link-local, which is where the cloud metadata endpoint lives at `169.254.169.254` and `fe80::/10`, and the
  deprecated site-local `fec0::/10`
- RFC1918 (`10/8`, `172.16/12`, `192.168/16`) and IPv6 unique-local `fc00::/7`
- "this network" `0.0.0.0/8`, multicast, the reserved `240.0.0.0/4` and the broadcast address, carrier-grade NAT
  `100.64/10`, IETF protocol assignments `192.0.0.0/24` and `2001::/23`, the 6to4 relay `192.88.99.0/24`, the
  benchmarking range `198.18/15` and the IPv6 discard prefix `100::/64`
- the IPv6 forms that carry an IPv4 address: IPv4-mapped and IPv4-compatible addresses are judged as the IPv4
  address inside, and IPv4-translated `::ffff:0:0:0/96`, NAT64 `64:ff9b::/96` and `64:ff9b:1::/48`, 6to4
  `2002::/16` and Teredo (inside `2001::/23`) are refused whole

Only `http` and `https` urls are accepted. Four details matter, because checking the string alone is not enough:

- **The address decides, not the name.** The check runs in the dialer's control hook, immediately before connect,
  on the address the socket is about to use. A hostname that answers publicly while the url is saved and answers
  `127.0.0.1` when the request is made is refused at that second point, so DNS rebinding does not get past it.
  The check done when a url is saved is a courtesy that gives an immediate error for the obvious case; it is not
  what the guard rests on.
- **Redirects.** A webhook or channel delivery answered with a 3xx stops there and is recorded as a failed attempt
  carrying that status; following it would take the signature headers to a host that passed no check. A sync
  source may redirect within its own origin, and every hop is checked again by the guard and by the dialer.
- **No proxy.** `HTTP_PROXY` and friends are ignored on these paths, because a proxied request dials the proxy and
  the guard would then be inspecting the proxy's address rather than the destination's.
- **Refusals say little.** A refusal reads "address not allowed" and names neither the address a name resolved to
  nor why a connection failed. A webhook or channel failure is recorded only as a category (`endpoint address is
  not permitted`, `endpoint host could not be resolved`, `endpoint did not answer in time`, `endpoint could not be
  reached`), and a sync run reports "address not allowed" or "reaching jira" rather than a transport error,
  because a precise error turns a delivery log or a run result into a port scan of your network.

A webhook or channel url that embeds a username or password (`https://user:pass@host/hook`) is refused outright.
Send a credential in a header your receiver checks, or in a path segment you treat as a bearer.

### Allowing an internal target

Some deployments do reach something inside the network: a tracker on the office network, a queue bridge on the
same host, a service on the cluster network. That is allowed only when the operator turns it on, never by a
tenant, and it is off by default:

- `server.egress_allow` lists the addresses, CIDR ranges, host names and `.suffix`es that may be reached although
  they are internal, for every tenant. Prefer the narrowest entry that works: `10.20.0.15/32` over `10.0.0.0/8`.
- `server.egress_allow_private: true` opens every internal address. Use it only when every tenant is trusted with
  the server's network.
- `webhooks.allow_private_targets: true` opens every internal address for webhooks and inbox channels alone.

A command run against the database directly, such as `tix sync run` without a server, is the operator's own
process: its sync reaches whatever the operator's network allows, whatever these keys say. Webhook and channel
deliveries it drains stay held to them, because those urls are a tenant's whichever process sends to them. See
[configuration.md](configuration.md#keys).

## Single sign-on

Providers are per tenant and configured by tenant admins (`tix tenant sso add`), so there is nothing to turn on
in `tix serve` beyond three things:

- `auth.totp_key` must be set: it seals each provider's client secret and the sign-in between its two steps.
  Every replica needs the same value, and losing it means storing every client secret again.
- `server.public_url` should be set, so the redirect URL to register, `PUBLIC_URL/login/sso/callback`, and a SAML
  provider's `PUBLIC_URL/login/sso/saml/KEY/acs` and `PUBLIC_URL/login/sso/saml/KEY/metadata`, are known and
  printed. SAML needs HTTPS, because the IdP's post back to tix is cross-site. Behind a proxy, the forwarded
  scheme decides whether the callback is `https`; see [Behind a reverse proxy](#behind-a-reverse-proxy).
- An identity provider on an internal address needs its host in `server.egress_allow`, as an internal webhook
  target does.

Every answer from an identity provider is capped at 2 MiB after decompression and 15 seconds. An issuer's
discovery document is read once per hour per issuer, and a failed read is remembered for 30 seconds, so sign-in
attempts against an issuer that is down or misbehaving do not each fetch it again.

`auth.mode` stays `token`; `oidc` there is refused. Keep at least one global admin with a password, which is the
way back in to a tenant that turned passwords off. See [sso.md](sso.md).

## Self-service sign-up

Accounts are made by administrators, invites, SCIM or single sign-on unless the operator turns sign-up on.
With `--signup open` (or `auth.signup.mode: open`) and `--signup-tenant KEY`, anyone who can reach the server
can create an account at `/signup`, with `tix signup`, or with `POST /api/v1/auth/signup`. `--signup domains`
with `--signup-domains example.org` takes only addresses at the listed domains, matched exactly. The keys are
in [configuration.md](configuration.md#self-service-sign-up).

What a new account gets:

- an actor and a membership in the tenant `--signup-tenant` names, and nothing anywhere else;
- the role `--signup-role` gives, `viewer` unless `member`; `admin` is refused at start-up, the service refuses
  it again, and no form or JSON field chooses the role;
- no session: the person signs in next, so the tenant's second factor policy and session settings apply as
  they do to anyone.

Where sign-up is not offered, it does not exist: while the mode is `off` (the default), on any tenant but the
configured one, and on a tenant that turned password sign-in off, `/signup` and `POST /api/v1/auth/signup`
answer 404, `tix signup` exits 3, and the sign-in screen has no link. Clients find out whether it is offered from
`GET /api/v1/auth/sso/options`, which carries `sign_up` (the role, and the domains in `domains` mode) only
when it is.

How it holds up against abuse:

- The answer is the same, `200` with the address and a message, whether the address was free or already
  held by an account of any tenant. A taken address writes nothing and changes nothing; the request log names
  it `signup_address_taken`. A taken handle gets a number added rather than a refusal. The password is hashed
  before the address is looked up, so both paths cost an argon2 hash.
- Sign-up posts are throttled per client address, apart from sign-in: 5 at once, then one every 10 minutes,
  answered 429 with `Retry-After`. Behind a proxy, set `server.trusted_proxies` so the client address is the
  visitor's and not the proxy's; see [Behind a reverse proxy](#behind-a-reverse-proxy).
- The browser form carries the CSRF token like every other form. The password rule is the administrator's:
  at least 12 characters.
- Each account created writes `user.signup` to the tenant's audit log, recorded by the system actor, and
  `account.created` to the person's account log.

What it does not do: tix sends no email, so nobody proves they own the address they sign up with. Anyone can
register an address that is not theirs, and the domain list limits how an address is spelt, not who holds it.
The real owner of such an address then cannot sign up and needs an administrator to remove or reset the
account. Where ownership matters, use invites or single sign-on instead. Sign-up never applies to SSH: a key no
account holds is refused whatever the mode.

## systemd

```ini
[Unit]
Description=tix
After=network-online.target

[Service]
Type=simple
User=tix
Environment=TIX_DATABASE_DSN=sqlite:///var/lib/tix/tix.db
ExecStart=/usr/local/bin/tix serve --listen 127.0.0.1:8080
Restart=on-failure

NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict
ProtectHome=true
ReadWritePaths=/var/lib/tix

[Install]
WantedBy=multi-user.target
```

`--shutdown-timeout` bounds how long a stop waits for in-flight requests, so keep systemd's `TimeoutStopSec`
above it.

## Containers

Every release publishes a runtime image to GitHub Container Registry, so running tix in a container needs no
build:

```sh
podman volume create tix-data
podman run -d --name tix -p 127.0.0.1:8080:8080 -v tix-data:/data \
  ghcr.io/heliopsy/tix:0.75.0  # x-release-please-version
```

That is the whole command. The image already carries the database path, the bind address and the subcommand,
which is why nothing here sets them; [What the image decides for you](#what-the-image-decides-for-you) lists
what they are.

### Tags

<!-- x-release-please-start-version -->

| Tag | Moves |
| --- | --- |
| `ghcr.io/heliopsy/tix:0.75.0` | never: one release, one digest |
| `ghcr.io/heliopsy/tix:MAJOR.MINOR` | forward over every patch in that minor series |
| `ghcr.io/heliopsy/tix:latest` | forward over every release, including across a breaking change |

<!-- x-release-please-end -->

There is deliberately no `:0`. release-please runs `bump-minor-pre-major` here, so before 1.0 a breaking change
arrives as a minor bump: a `:0` tag would carry a deployment from 0.6.x to 0.7.x across exactly the break the
version scheme exists to announce, and nobody would have typed a version to find out. The widest tag that can
carry a compatibility promise is therefore the minor series. `just image-tags-check` enforces the policy.

Pin the patch tag for anything you depend on, `:0.6` if you want patches, `:latest` only to try the project out.

One manifest list covers `linux/amd64` and `linux/arm64`, so the same reference works on both and the engine
picks the child for the host it is on.

### What the image decides for you

| | Value | Why it is in the image rather than in your command |
| --- | --- | --- |
| Base | `gcr.io/distroless/static-debian12:nonroot` | Builds are `CGO_ENABLED=0` with a pure-Go SQLite driver, so there is no libc to ship. There is also no shell: `kubectl exec` or `podman exec` has to name `/usr/local/bin/tix`, not `sh` |
| User | uid `65532`, distroless nonroot | Numeric, so a host or a Kubernetes `runAsNonRoot` check can resolve it without reading the image's passwd file |
| `TIX_DATABASE_DSN` | `/data/tix.db` | The one path a volume has to cover, so an operator mounts one directory and is done |
| `VOLUME ["/data"]` | | Declares it, so an engine that is given no volume at least does not write the database into the container layer |
| `TIX_SERVER_LISTEN` | `0.0.0.0:8080` | Without an address the server binds loopback inside its own network namespace: it starts, logs `listening`, and resets every connection to the port it exposes. `0.0.0.0` here is the container's namespace, not your network; the boundary is what you publish with `-p` or a Service |
| `EXPOSE` | `8080` | |
| `CMD` | `serve --insecure-no-tls` | `--insecure-no-tls` has no configuration key, so there is nothing to set: the flag is the acknowledgement that this process faces a network in clear text. It is on the command line so that overriding the command is what it takes to drop it |

**This image terminates no TLS.** Publish the port on `127.0.0.1` and terminate outside it, or override the
command to pass `--tls-cert` and `--tls-key` over a mounted certificate. See
[Behind a reverse proxy](#behind-a-reverse-proxy).

**Cookie security is left at `auto` in the image.** Behind a TLS ingress, set `TIX_SERVER_TRUSTED_PROXIES` to
the ingress's addresses, or `TIX_SERVER_COOKIE_SECURITY=always`, or the session cookie goes out without
`Secure`; the warning above says so in the log. The image does not default to `always` because the command at
the top of this section is plain HTTP: a browser refuses a `Secure` cookie set over `http://`, with an exception
for `localhost` that not every browser makes, so sign-in would fail with no error on the page for anyone trying
the image out, or reaching it across a trusted LAN, without a proxy.

The address can still be argued on the command line: `--listen 0.0.0.0:8080` says the same thing as the
variable. The variable is the default because that is the layer a container has.

### A bind mount needs chowning, a named volume does not

A named volume works because the engine initialises an empty one with the ownership the image declares, so uid
65532 owns `/data` and can create the database. A bind mount does not: it keeps whatever the host directory
already had, and the non-root process cannot write there. The failure is a startup error and an exit, not a
degraded server:

```text
error: internal: reading journal mode for "/data/tix.db": unable to open database file (14)
```

Error 14 is SQLite's `SQLITE_CANTOPEN`, which covers a path that is not there and a path the process may not
write alike, so the message cannot tell you which one you have. On a fresh mount it is almost always ownership.
If you mount a host directory, chown it to the image's user first:

```sh
chown 65532:65532 /srv/tix-data      # rootless podman: podman unshare chown 65532:65532 /srv/tix-data
podman run -d --name tix -p 127.0.0.1:8080:8080 -v /srv/tix-data:/data \
  ghcr.io/heliopsy/tix:0.75.0  # x-release-please-version
```

Prefer a named volume unless you have a reason to want the files where you can see them. In Kubernetes the
equivalent is `fsGroup`, which the manifest below sets.

`fsGroup` interacts with the SSH host key. Kubernetes defaults `fsGroupChangePolicy` to `Always`, which
recursively adds group-rw to every file on the volume at mount time, so the mode 0600 that `tix` writes the
host key with comes back as 0660 on the next mount. `tix` narrows it back to 0600 at startup and logs a
warning that it did. Versions before 0.17.0 refused to start instead, which showed up as a pod that installed
and ran fine and then crashlooped at its first restart, usually a rollout, so it read as the upgrade having
broken it. Setting `fsGroupChangePolicy: OnRootMismatch` avoids the rewrite entirely and is worth doing
anyway on a large volume, because it skips the recursive pass once the volume root already matches.

Back `/data` with local storage either way. A named volume on the container host is fine; an NFS- or SMB-backed
volume, or a network block device mounted from another host, is not: `tix` refuses to open a SQLite database it
detects on one, for the reasons in [scaling.md](scaling.md#sqlite). Run PostgreSQL instead if the deployment
needs its database on shared storage.

Against PostgreSQL in the same compose file or pod, raise `TIX_DATABASE_CONNECT_TIMEOUT` above its `15s`
default. The database is often still starting when this process first reaches it, and the startup check
refuses to serve rather than waiting past its timeout, so a database that is merely slow to accept the first
connection reads as an unreachable one. See [configuration.md](configuration.md).

### Verifying the image

The image is signed with cosign in keyless mode, which means there is no public key to fetch and distribute:
the signature is backed by a short-lived certificate Sigstore issued to the release workflow's OIDC identity.
Verification is therefore a claim about *which workflow in which repository* produced the bytes, and you have to
say what you expect that to be, or you have checked nothing:

<!-- x-release-please-start-version -->

```sh
cosign verify \
  --certificate-identity 'https://github.com/Heliopsy/tix/.github/workflows/release.yaml@refs/heads/main' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  ghcr.io/heliopsy/tix:0.75.0
```

<!-- x-release-please-end -->

Three details in that identity are easy to get wrong:

- **The owner is capitalised.** A registry reference must be lowercase, so the image is `ghcr.io/heliopsy/tix`
  while the certificate names the repository as GitHub spells it, `Heliopsy/tix`. The two differ in the same
  command and both are right.
- **The ref is `refs/heads/main`, not the tag.** The release workflow is reached by a `workflow_dispatch` API
  call from the release-please workflow, because GitHub will not let a workflow's own token start another
  workflow by pushing a tag. A dispatched run's identity carries the branch it was dispatched on. If a release
  is ever built by pushing a tag by hand, that run's signature will read `refs/tags/vX.Y.Z` instead. Use
  `--certificate-identity-regexp` if you need to accept both.
- **It names `release.yaml`.** The identity is the workflow file, so it stops being satisfied if signing moves
  to another workflow. That is intended: it distinguishes this project's release job from anything
  else that can get a token from the same issuer.

The signature is made `--recursive`, so the two architecture manifests are signed as well as the list. Somebody
pulling on arm64 can verify the child they actually run, which a signature over the list alone would not let
them do:

<!-- x-release-please-start-version -->

```sh
digest=$(podman manifest inspect ghcr.io/heliopsy/tix:0.75.0 \
  | jq -r '.manifests[] | select(.platform.architecture == "arm64") | .digest')
cosign verify \
  --certificate-identity 'https://github.com/Heliopsy/tix/.github/workflows/release.yaml@refs/heads/main' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  "ghcr.io/heliopsy/tix@$digest"
```

<!-- x-release-please-end -->

**v0.6.0 carries no SBOM and no build provenance.** The release workflow attempts both, and for v0.6.0 both
failed: the attestations addressed a child digest the registry had not stored under that name, because podman
re-encodes manifests on push. A `cosign verify-attestation` against that release reports that no attestation
matched the predicate type, which is an accurate report of what is published rather than a problem at your
end. It is signed, not attested, and it stays that way: a published digest is not rebuilt.

v0.7.0 and later carry both. Two separate faults had to be fixed to get there. The first was the digest above.
The second was that the attestation addressed the git tag, `v0.7.0`, while the registry holds `0.7.0`: the
image tags drop the leading `v`, so every lookup asked for something that was never pushed and failed as a
bare `manifest unknown`. The workflow now verifies what it published, against the registry, as its own last
step, so a release that signs but does not attest fails rather than being found later.

Release archives are signed too, and `tix update` checks that signature before it installs anything. See
[upgrading.md](upgrading.md#what-is-checked).

### Kubernetes

One process, one database. The server runs the lease sweeper and the retention pruner as tickers, and exactly
one process may have them enabled against a given database, so this is a single replica with
`strategy: Recreate` rather than a Deployment you scale. A second replica would sweep the same leases twice and,
on SQLite, would be a second writer on a volume that only one node can mount. To run more than one, move to
PostgreSQL and disable the workers on all but one process with `--no-lease-sweeper` and `--no-retention-pruner`.
The SAML metadata refresher is safe on several, since a provider one process read is not due on another, but
`auth.saml_metadata_refresh: 0` on the others keeps it to one reader.

<!-- x-release-please-start-version -->

```yaml
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: tix-data
spec:
  accessModes: [ReadWriteOnce]
  resources:
    requests:
      storage: 5Gi
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: tix
spec:
  replicas: 1
  strategy:
    type: Recreate
  selector:
    matchLabels: { app: tix }
  template:
    metadata:
      labels: { app: tix }
    spec:
      securityContext:
        runAsNonRoot: true
        runAsUser: 65532
        runAsGroup: 65532
        # The volume arrives owned by root otherwise, and the non-root process
        # cannot create the database on it.
        fsGroup: 65532
      containers:
        - name: tix
          image: ghcr.io/heliopsy/tix:0.75.0
          ports:
            - containerPort: 8080
          volumeMounts:
            - { name: data, mountPath: /data }
          livenessProbe:
            httpGet: { path: /healthz, port: 8080 }
          readinessProbe:
            httpGet: { path: /readyz, port: 8080 }
          resources:
            requests: { memory: 128Mi }
            limits: { memory: 512Mi }
          securityContext:
            allowPrivilegeEscalation: false
            readOnlyRootFilesystem: true
            capabilities: { drop: [ALL] }
      volumes:
        - name: data
          persistentVolumeClaim:
            claimName: tix-data
---
apiVersion: v1
kind: Service
metadata:
  name: tix
spec:
  selector: { app: tix }
  ports:
    - { port: 80, targetPort: 8080 }
```

<!-- x-release-please-end -->

`readOnlyRootFilesystem: true` is safe because everything this process writes is under `/data`: serving, adding
a task and running the migrations all work with the rest of the filesystem read-only, which is worth keeping
because a static binary on distroless has nothing else it legitimately needs to write. TLS belongs to the
Ingress or the mesh in front of this; the container serves clear text, which is what `--insecure-no-tls` in the
image's command is acknowledging.

Probe both routes. `/healthz` says the process is up and `/readyz` says the database answers and its
migrations are applied, so a pod still opening its database, or waiting on a PostgreSQL that has not finished
starting, stays out of the Service rather than taking traffic it cannot serve. Neither needs a credential.
See [Health checks](#health-checks).

Keep `terminationGracePeriodSeconds` above `--shutdown-timeout` for the same reason systemd needs
`TimeoutStopSec` above it.

### Memory limit

`tix serve` reads the container's memory limit at start, from cgroup v2's `/sys/fs/cgroup/memory.max` or
cgroup v1's `memory.limit_in_bytes`, and sets the Go runtime's soft memory limit to 85% of it. Without that the
collector lets the heap grow to twice what is live before it runs, so a burst of requests that each allocate
briefly can take the process past the container's limit and have the kernel kill it while most of that memory
was already garbage. With the soft limit the collector runs harder as the heap nears it instead. The other 15%
is for what the container is charged and the runtime does not count, such as the binary and socket buffers.

The start log says what was chosen:

```text
level=INFO msg="memory limit" soft_limit_bytes=456340275 container_limit_bytes=536870912 reason="85% of the container's limit in /sys/fs/cgroup/memory.max"
```

Set `GOMEMLIMIT` to choose the limit yourself, for example `GOMEMLIMIT=400MiB`, or `GOMEMLIMIT=off` for none.
When it is set the runtime reads it and tix leaves it alone. A container without a limit, and a process outside
a container, get no soft limit unless `GOMEMLIMIT` gives one.

The soft limit is not a cap. A server whose live heap really does need more than the container allows is still
killed, after spending its last stretch collecting; give it a larger limit.

#### Sizing memory

The example sets no memory limit, because the right one depends on your team and your data. Measure before
you set one: `just load --users N --max-rss 0` seeds a scratch copy, drives N simulated people at it and
reports the server's steady and peak resident memory. Set the limit above the peak, not the steady figure,
since the kernel kills on the peak. Each password sign-in holds 64 MiB of argon2id memory while it runs, and
the number allowed at once is sized from the soft limit above, so the limit you set also decides how many
sign-ins run together: see [Password hashing memory](#password-hashing-memory). `just load --target URL`
drives a running instance read-only while you watch `kubectl top pod`. See
[testing.md](testing.md#load-testing).

### Building your own

You can also build the image yourself, which is how you get an unreleased commit, a patched dependency, or a base
image your organisation requires. `Containerfile` at the repository root is exactly what the release builds, and
`just image` produces it as `localhost/tix:latest`:

```sh
just image
just image-verify    # runs it and proves it serves, rather than only that it built
just image-scan      # trivy against the layers, not the source tree
```

`just image-multiarch` builds both architectures and assembles the manifest list. `just image-gate` is all of
it, and is what CI runs before a push.

## Backup

A SQLite database tix creates is written `0600`, and SQLite gives its `-wal` and `-shm` files the same mode, since
it holds password hashes and sealed secrets. A file that already exists keeps the mode it has, so a group a backup
job reads through is not taken away; `chmod 600` one created by an older release if nothing else needs it.

For SQLite, stop writers or use `sqlite3 tix.db ".backup out.db"` rather than copying a live file. A logical
alternative that works while the server runs, and is portable across engines:

```sh
tix export --comments --artifacts > snapshot-$(date +%F).ndjson
```

Restore into an empty database with `tix import --mode replace`. Try the restore before you need it: `--dry-run`
reports what would change without writing.

## Upgrades

Migrations run automatically when the database is opened, and `tix doctor` reports the applied schema version.
Take a backup before upgrading a shared deployment, and roll one process at a time only after confirming the new
version's migrations have been applied.

One behaviour change needs an action rather than a backup: `tix ssh` now serves enrolled keys by default and
the sandbox is behind `--demo`. See
[Upgrading a listener that relied on the sandbox](#upgrading-a-listener-that-relied-on-the-sandbox).

## The terminal interface over SSH

`tix ssh` serves the terminal interface over SSH. tix is the SSH server: there is no sshd, no system user
and no shell. A client connects, proves a public key, and lands on a board.

There are two modes, and the safe one is the default:

- **Enrolled**, the default. Only a key somebody recorded against an actor is accepted, and the session holds
  exactly that actor's authority. This is the mode for putting your team on your real board.
- **Demo**, behind `--demo`. Any key is accepted and handed a seeded ephemeral tenant of its own. This is the
  mode for a public sandbox, and it takes a database of its own.

```sh
# enrolled, beside the web interface, one process
tix serve --db /var/lib/tix/tix.db --ssh-listen 127.0.0.1:2222

# enrolled, on its own
tix ssh --db /var/lib/tix/tix.db

# the sandbox
tix ssh --demo --db /var/lib/tix/demo.db
```

The default used to be the sandbox. If you are upgrading, read
[Upgrading a listener that relied on the sandbox](#upgrading-a-listener-that-relied-on-the-sandbox).

### Enrolling a key

A public key is the only credential: there is no password, no keyboard-interactive and no fallback. Enrol
the public half, never the private one:

```sh
tix user key add --file ~/.ssh/id_ed25519.pub --actor ada --label laptop
tix user key ls --actor ada
tix user key rm 01JB2K3M4N5P6Q7R8S9T
```

`--actor` takes a handle or an identifier and defaults to you, so enrolling somebody else's key means naming
them, and doing that needs authority over that actor in the tenant. `--file -` reads standard input:

```sh
ssh-add -L | head -1 | tix user key add --file - --actor ada
```

`--dry-run` reports what would be enrolled without writing. `--label` is a note for telling one key from
another.

In the browser, `/admin/ssh-keys` lists your own keys, and its Actor box lists another actor's on the same
`token:admin` that `tix user key ls --actor` needs: `/admin/ssh-keys?actor=ada`. Enrolling there always
enrols against your own actor.

What is stored is the parsed key alone. The comment `ssh-keygen` writes on the end is dropped, and a line
carrying authorized_keys options such as `command=` or `no-pty` is refused rather than accepted with the
options quietly discarded. Two spellings of one key are one identity, so re-enrolling the same key in a
tenant is a conflict, not a second row.

Exit codes: `add` gives 2 for an invalid key, 3 for an unknown actor, 4 for a key already enrolled and 5 for
permission denied. `rm` gives 3 for an unknown key and 5 for permission denied.

`tix user key ls` defaults to your own actor, so an administrator looking for somebody else's key has to pass
`--actor`. Revoked keys are listed too, carrying a revocation time rather than being omitted: a key that
stopped working is usually the one being looked for.

The same three operations are on the API at `/api/v1/ssh-keys` (`GET`, `POST`, and `DELETE
/api/v1/ssh-keys/{id}`) and in the web interface at `/admin/ssh-keys`.

### Signing in from the command line with a key

An enrolled key also gets a command line session, instead of a password:

```sh
tix --server https://tix.example login --ssh-key                         # ssh-agent, then ~/.ssh/id_*
tix --server https://tix.example login --ssh-key=~/.ssh/work_ed25519     # this key only
TIX_SESSION=$(tix --server https://tix.example login --ssh-key -o json | jq -r .token)
```

Alone, `--ssh-key` tries every key `ssh-agent` holds, then `~/.ssh/id_ed25519`, `id_ecdsa` and `id_rsa`,
and stops at the first one enrolled for you. With `=PATH` it uses that private key only, and asks for its
passphrase on the terminal with echo off. The session is the one `tix login --email` issues, with the same
lifetime, and the audit log records the sign-in as `user.login` with `method` `ssh-key`.

The server issues a nonce valid for two minutes, signed rather than stored, and naming the tenant and the
host it was asked on. The CLI signs it exactly as `ssh-keygen -Y sign -n tix-login@HOST` would, taking
`HOST` from the server address it was given, never from the server: a signature made for one server is
refused by another, and one made for git or file signing (`git`, `file` namespaces) is refused everywhere.
`ssh-rsa` (SHA-1) signatures are refused; RSA keys sign with `rsa-sha2-512`.

A nonce is single use per key. Accepting it records the key's last use at or after the nonce's issue time,
in the same transaction as the session, with a conditional update, so a replay of a captured nonce and
signature is refused even on another replica. A newer nonce, or the key opening a terminal session in the
meantime, supersedes an older one; the CLI just asks again. Challenges are signed under a key derived from
`auth.totp_key`, or a random one per process when none is set: several replicas behind a balancer without
sticky routing need `auth.totp_key` for this as they do for second factors.

The tenant is the one the server address resolves to, as for a password. A key enrolled in two tenants
signs in to whichever one the address names, and the CLI sends its configured tenant so a mismatch is
refused (exit 2) rather than signing in somewhere unexpected.

**The key replaces the password, not the code.** A person with a TOTP enrolment, or in a tenant requiring
one on the command line, is asked for the code after the key, exactly as after a password. A key is often a
file beside the shell, or an agent forwarded to hosts its owner does not control, so the factor the person
or the tenant chose stays in front of the session.

Refusals exit 5 and say which check failed: the key is not enrolled in this tenant, it was revoked, the
signature does not verify, it was made for another namespace, the challenge expired or was already used.
The enrolment status of a key is only ever disclosed to whoever proved they hold it. There is no counter on
this step, as there is none on the password step: a signature cannot be guessed. The code step after it
keeps its own lockout.

### The username selects the tenant

A fingerprint identifies the actor. A key enrolled in two tenants speaks for a different actor in each, and
SSH offers the server only one other field before authentication, so the username carries the tenant.

A key enrolled in exactly one tenant needs no username. Use the neutral default:

```sh
ssh -p 2222 tix@tix.example.com
```

A key enrolled in several is resolved by naming one, using the tenant key:

```sh
ssh -p 2222 acme@tix.example.com
```

Connecting without naming one is refused, and the refusal names the tenants to choose between:

```console
$ ssh -p 2222 tix@tix.example.com
tix: this key is enrolled in more than one tenant: connect as one of acme, default, for example `ssh acme@host`
```

No tenant is picked on your behalf. Guessing would drop somebody into the wrong board.

### The command picks the interface

The session's command names what to open, the way every other ssh service takes a command. The username
already carries the tenant, so the command is the only field left to say this in.

| Command | Opens |
| --- | --- |
| nothing | the start menu, one row per interface; a `--demo` sandbox opens its seeded board instead |
| `board` | the project list |
| `board KEY` | that project's board, whatever its key is spelled like |
| `KEY` | that project's board, which is what `tix tui -p KEY` is locally |
| `watch [KEY...] [flags]` | the live event stream `tix watch` prints |
| `task ls -o json`, `export tasks -p KEY`, ... | runs that tix command as the key's actor; see [Commands over ssh](#commands-over-ssh) |

The interfaces come from one registry in `internal/tui/interfaces.go`. The start menu draws a row for each,
the listener keeps a launcher for each, and a refused command lists each one's usage, so a new interface
shows up in all three places and a test fails if it does not.

ssh allocates a terminal for an interactive session but not for one with a command, and a board has
nothing to draw on without one, so pass `-t` when you name a board:

```sh
ssh -t -p 2222 tix@tix.example.com infra
```

A key that names a project you cannot reach opens the project list and says so, rather than closing the
connection. Anything that could not be a project key, or several words led by neither an interface nor a
tix command, is refused before a session is built, naming what does exist:

```console
$ ssh -p 2222 tix@tix.example.com ls -la
tix: tix serves its interfaces and commands, not a shell: run one of `board [KEY]`, `watch [KEY...] [--project REF] [--type TYPE] [--actor ID] [--since N] [--limit N] [-o table|ndjson]`, name a project key to open its board, or run a tix command such as `task ls`
```

#### A project keyed like an interface or a command

`watch` and `board` are reserved as the first word, in any case, because a project key may be spelled
either way and the command has to mean the same thing on every tenant. A project keyed `watch` opens with
`board watch`.

Every top-level word of the tix command line is reserved too, exactly as spelled: `task`, `project`,
`stats`, `login`, `config` and the rest. Command words are lowercase and compared exactly, so
`ssh ... TASK` still opens the project keyed `TASK`, and `ssh ... task` runs the command. `board task`
opens it in any case. Every other key still opens as a bare word, so `ssh ... infra` is unchanged.

#### `watch` over ssh

```sh
ssh -p 2222 tix@tix.example.com watch                          # every project
ssh -p 2222 tix@tix.example.com watch infra --type 'task.*'    # one project, task events
ssh -p 2222 tix@tix.example.com watch --since 42 -o ndjson | jq .type
ssh -t -p 2222 tix@tix.example.com watch infra                 # coloured, in a terminal
```

It prints the lines `tix watch` prints, through the same renderer, as the key's actor and in its tenant;
subscribing needs `event:subscribe`, as everywhere else. It takes the flags `tix watch` takes:
`--project`, `--type`, `--actor` (each repeatable or comma-separated), `--since`, `--limit` and `-o
table|ndjson`. Unlike `tix watch --project`, which takes identifiers, a project here is a key or an
identifier, given as a bare word or with `--project`, and each is resolved under the project read check
before the stream starts: one you cannot read is refused rather than silently matching nothing. The
banner (`watching as ada, filtering on project=infra; ctrl-c to stop`) goes to standard error, so a pipe
sees only events.

Without `-t` there is no terminal: lines are plain, with no escape codes, and ctrl-c is handled by your
ssh client, which closes the connection. With `-t` they are coloured when the terminal type takes colour
(`NO_COLOR`, `TIX_NO_COLOR` and `TERM=dumb` opt out, as for the board), and ctrl-c, ctrl-d or `q` ends
the stream with exit status 0.

The stream ends when the client disconnects, when the keepalive limit is reached (see
`--keepalive-interval` and `--keepalive-max-missed`), when an administrator ends it with
`tix connection kill`, and on shutdown, where a stream still open at the drain deadline is told the
server is shutting down. `--idle-timeout` does not apply: a watch has no keystrokes by design, and the
keepalive is what notices a client that has gone.

#### The start menu

A hosted session with no command lands on the start menu: Boards opens the project list, and Watch opens
the live activity view, narrowed to a project picked with `←`/`→` on its row. `~` returns to the menu
from anywhere in the interface. See [tui.md](tui.md#the-start-menu).

A key nobody enrolled gets a refusal that says nothing about what exists:

```console
$ ssh -p 2222 tix@tix.example.com
tix: this key is not enrolled here: ask an operator to enrol it with `tix user key add`
```

Naming a tenant that exists and naming one that does not are answered the same way, and the ambiguity message
names only tenants that key is already enrolled in.

A global admin is no exception: the flag does not make them a member of any tenant, so their key is "not
enrolled here" in a tenant until they join it and enrol the key there. See
[Global admins](tenancy.md#global-admins).

Connections are rate limited per source address: a burst of 5 back to back, then one more a minute (60 an
hour), set with `--rate-per-hour` and `--rate-burst`. A connection over the limit still authenticates and is
then refused with exit status 1 and how long to wait:

```console
$ ssh -p 2222 acme@tix.example.com
tix: too many connections from this address; try again in 42 seconds
```

Every connection counts, enrolled key or not, including each `ssh host COMMAND`. The wait is until the next
token, so a script that opens a connection per command and hits the limit can run one more command a minute
until it stops for a few minutes. Raise `--rate-burst` and `--rate-per-hour` for such a script.
Behind a load balancer, name it in `ssh.trusted_proxies` so the limit counts clients and not the balancer
(see below).

### Commands over ssh

An enrolled key can run tix commands with nothing configured on the client: no context, no token. The
command runs inside the server process, against the server's own service, as the key's actor and in the
tenant the username selects. Nothing is started: there is no shell, no program run, and the server's
environment and configuration files are not visible to it.

```sh
ssh -p 2222 acme@tix.example.com task ls -o json
ssh -p 2222 acme@tix.example.com 'task add "Rotate the staging certs" -p infra'
ssh -p 2222 acme@tix.example.com export tasks -p infra > infra.csv
ssh -p 2222 acme@tix.example.com import tasks -p ops --dry-run < infra.csv
ssh -p 2222 acme@tix.example.com export > snapshot.ndjson
```

Standard input, output and error are the session's, and the session ends with the exit code the command
line would have returned, so redirection, pipes and `$?` work as they do locally. Your local shell joins
the words before ssh sends them, and the server splits them again by shell rules without running a shell,
so quote a title with spaces twice, as in the second line.

What runs:

- **Exactly the CLI bindings of the capability registry**, and the commands that only format one of their
  results, less the ones exempted for ssh. `task link` formats `task show` and runs wherever it does: it
  prints the task's `web_url`, refuses `--base`, and exits 2 naming `server.public_url` on a server that
  does not set it. `login` and
  `logout` are exempted: the key is the credential, and there is no local configuration to write. Commands
  the registry does not bind at all, `config`, `ctx`, `serve`, `init`, `tui`, `mcp`, `docs`, `completion`,
  `update`, `doctor`, `demo`, `claim exec` and the rest, are cut from the command tree before it runs, and
  refused with exit status 2. `watch` is the event stream interface above.
- **No target or credential flags.** `--db`, `--server`, `--token`, `--ctx`, `--config`, `--tenant`,
  `--no-discovery`, `--allow-network-fs` and every `--log-*` flag are refused with exit status 2. A session
  works in its key's tenant and nowhere else.
- **No file on the server.** Every flag or argument that names a path, `--out`, `--mapping`,
  `--save-mapping`, `--lines`, `--icon-file`, `--file`, `--mapping-file`, the file argument of `import tasks`,
  `bundle import` and `workflow put -f`, refuses anything but `-` with exit status 2. Redirect instead.
  `domain add --cert` and `--key` name certificate files on the server and are refused too.
  `sync source add --mapping` and `--file`, which name files the server reads when the source runs, are
  refused for the same reason; upload the mapping with `--mapping-file -`.
- **The same authority as everywhere else.** The key carries no scopes of its own. Every call is judged by
  the service against the actor's role in the tenant, and a global admin command such as `tenant create`
  needs the person behind the key to be a global admin. A demo listener runs no commands at all, because a
  sandbox key is a stranger and a command such as `webhook put` makes the server reach out to an address the
  caller picks.
- **A global admin's key administers every tenant.** A person who is a global admin keeps that standing
  over ssh, so their key alone, plus the second factor where one is owed, reaches `tenant create`,
  `tenant user ...`, `global-admin ...` and the other commands that act across tenants. Treat such a key
  like the account's password and a second factor together: enrol it only from a machine you trust, and
  require a second factor for ssh in the tenants global admins belong to.

Every change a command makes is audited with `via=ssh`, the key's fingerprint and the client address, and
`source=cli`.

**The second factor** is owed exactly when a board session with the same key would owe it: the tenant
requires one for ssh, or the person holds one. With `-t` the session asks at the prompt a board session
uses. Without a terminal, which is the case for anything piped, send the current code as an environment
variable, checked once:

```sh
ssh -o SetEnv=TIX_CODE=123456 -p 2222 acme@tix.example.com task ls
```

A command that owes a factor and sends neither is refused before it is read. Enrolling needs a terminal:
open the board once with `ssh -t`. The factor is judged on the ssh surface, so `user totp rm` over ssh is
refused in a tenant that requires one for ssh, the same as from the board.

**Limits.** A command holds a session slot like any session (`--max-sessions-per-key`), counts against the
connection rate limit (`--rate-per-hour`, 60 an hour per address by default, which a busy script will want
raised), shows in `tix connection ls` and ends with `tix connection kill`. It reads at most
`server.max_import_bytes` of standard input, the limit an import over HTTP has, and fails past it rather
than importing a file cut short. It is stopped after 15 minutes, and sooner when nothing has read its output
for two minutes, so a client that stopped reading gives its slot back. Its key is resolved again every 30
seconds while it runs: a revoked key, a disabled or removed person or a changed role stops it with exit
status 5. A command line may carry 128 words of at most 4 KiB each; a word with a control character other
than tab or newline is refused.

An export is written to a spool, memory first and a temporary file past 8 MiB, and only then sent, over ssh
and over HTTP alike, so a client that reads slowly holds no database connection while it does. A tenant
runs at most two exports at once; a third is refused with exit status 4, or 409 over HTTP, until one ends.

Standard input and output are passed byte for byte even under `-t`, so an export redirected to a file is the
same file with or without a terminal. Standard error gets carriage returns under `-t`. Interactive
confirmations see a terminal only with `-t`, and accept the enter key a raw terminal sends; a script passes
the flag that skips them.

### The zero-configuration `local` actor cannot use the hosted listener

This looks exactly like a bug the first time you hit it.

A CLI with no configuration runs as an implicit actor called `local`, which holds `ScopeAll` in-process. It
has no `tenant_members` row. The enrolled lookup reads authority from membership, so a key enrolled against
`local` authenticates, opens a session, and then holds no scopes at all:

```console
$ tix user key add --file ~/.ssh/id_ed25519.pub --db /var/lib/tix/tix.db
enrolled SHA256:w2wQhqhgmnIU01ZAXN279/kVpeLT94MoitXJddsSuVE

$ ssh -p 2222 tix@localhost
tix │ as local │ ◌ disconnected, retrying
0 projects │ ✗ forbidden: missing required scope
0 projects │ ✗ event stream: forbidden: missing required scope
```

Nothing is broken. The key is enrolled against an actor that is not a member of anything.

Create a real actor and enrol against that:

```sh
tix user create ada@example.com --handle ada --role admin --db /var/lib/tix/tix.db
tix user key add --file ~/.ssh/id_ed25519.pub --actor ada --db /var/lib/tix/tix.db
```

```console
$ ssh -p 2222 tix@localhost
tix │ as ada │ ● live
4 projects │ ✓ connected
```

`tix user key add` without `--actor` enrols against whoever you are, which on a zero-configuration CLI is
`local`. Pass `--actor` when enrolling for a hosted listener.

### Revocation reaches live sessions at the next recheck

`tix user key rm ID` stops the key authenticating immediately. Sessions the key already holds are closed
at the listener's next recheck, and the command says so:

```console
$ tix user key rm 01JB2K3M4N5P6Q7R8S9T
sessions this key already holds close at the listener's next recheck, within 30 seconds
```

Every open board, watch and [command](#commands-over-ssh) resolves its key again every 30 seconds. A
revoked key, a person disabled in this tenant or at account level (from any tenant, or by SCIM), a member
removed from the tenant and a changed role all close the session, with a line on its standard error. The
same checks refuse a new connection. To cut a session sooner, use `tix connection kill`. See
[Live connections](#live-connections).

### Flags

These apply in both modes:

| Flag | Default | Effect |
| --- | --- | --- |
| `--demo` | off | accept any key and give it a seeded ephemeral tenant, instead of serving enrolled keys |
| `--listen` | `127.0.0.1:2222` | address to bind |
| `--host-key` | beside the database | persisted host key, generated on first run at mode 0600 |
| `--allow-public` | off | allow a non-loopback bind |
| `--rate-per-hour` | `60` | connections per hour from one source address |
| `--rate-burst` | `5` | connections one source may make back to back |
| `--idle-timeout` | `30m` | how long a session may sit idle with nobody typing |
| `--keepalive-interval` | `30s` | how often a client is asked whether it is still there |
| `--keepalive-max-missed` | `3` | unanswered keepalives before the connection is dropped |
| `--max-sessions-per-key` | `3` | sessions one key may hold at once |
| `--max-sessions` | `100` | sessions the listener may hold at once |

These shape the sandbox and do nothing without `--demo`:

| Flag | Default | Effect |
| --- | --- | --- |
| `--tenant-ttl` | `6h` | how long a sandbox survives without a visit |
| `--reap-interval` | `10m` | how often expired sandboxes are deleted |
| `--max-tenants` | `200` | live sandboxes before a new key is refused |
| `--max-tasks` | `200` | tasks one sandbox may hold |
| `--lease-ttl` | `2m` | lease length in a seeded sandbox |

Every one of these is also a configuration key under `ssh.` with a generated `TIX_SSH_*` variable, so a
container deployment does not have to reach the command line for any of it. The flag wins where one was
given; see [configuration.md](configuration.md) for the key list and the layer order.

```sh
# the same listener, configured rather than flagged
TIX_SSH_LISTEN=0.0.0.0:2222 TIX_SSH_ALLOW_PUBLIC=true TIX_SSH_DEMO=true TIX_SSH_MAX_TENANTS=500 \
  tix ssh --db /var/lib/tix/demo.db
```

### Behind an L4 proxy

An SSH stream carries no headers, so a proxy that terminates TCP in front of the listener, HAProxy, an AWS NLB or
an nginx `stream` block, cannot say who the client is the way a reverse proxy does over HTTP. Without being told,
tix sees every connection as coming from the proxy. That shows in the logs and in `tix connection ls`, and it also
breaks the rate limit: `--rate-per-hour` is an allowance per source address, so one bucket for the whole internet
throttles all of your users together while handing a single attacker the allowance meant for everybody.

The fix is the PROXY protocol, which the proxy prepends to the connection before any SSH byte. Name the proxy
in `ssh.trusted_proxies` and the listener reads it:

```yaml
ssh:
  listen: 0.0.0.0:2222
  allow_public: true
  trusted_proxies: [10.0.0.7, "10.1.0.0/16"]
```

```sh
TIX_SSH_TRUSTED_PROXIES=10.0.0.7,10.1.0.0/16 tix ssh --db /var/lib/tix/tix.db
```

The matching HAProxy front end sends a version 2 header:

```haproxy
listen tix-ssh
    bind 0.0.0.0:22
    mode tcp
    timeout connect 5s
    timeout client  1h
    timeout server  1h
    server tix 10.2.0.4:2222 send-proxy-v2
```

`send-proxy-v2` is what matters; `send-proxy` emits the version 1 text line and is accepted too. The address in
`ssh.trusted_proxies` is the one HAProxy connects **from**, which on a multi-homed proxy is not always the one it
listens on. Check it against the listener's own logs before trusting a guess.

Four things to know:

- **It is default-deny, and it has to be.** Any client can prepend a PROXY header. If the listener believed one
  from anybody, forging a source address would be trivial, and the rate limit this exists to fix would be the
  first thing to go. With `ssh.trusted_proxies` empty, the default, no header is read from anyone and nothing is
  consumed from any stream. Trust is decided on the address the kernel reports for the peer, never on anything
  the connection carries.
- **`server.trusted_proxies` does not grant it.** That key is the HTTP reverse proxy's. The two need not be the
  same host, so the SSH listener consults its own list and nothing else.
- **A listed peer that sends no valid header is closed.** Accepting it as the proxy would bring back the single
  bucket for whichever connection went wrong, and make a half-configured proxy look as though it were working.
  So a misconfiguration is loud: connections through the proxy stop, rather than quietly sharing one allowance.
  A peer that connects and sends nothing is closed once the handshake deadline passes, and delays no other
  connection while it stalls.
- **Direct clients still work.** A peer that is not on the list is served exactly as before, header or no header,
  so a listener reachable both through the proxy and directly needs no second port.

Once it is on, `tix connection ls`, the session records and every log line naming a source carry the client's
address rather than the proxy's, and the rate limit counts each client separately.

### Both listeners in one process

`tix serve --ssh-listen <addr>` runs the SSH listener beside the HTTP server, over one database, under one
shutdown, next to the lease sweeper, webhook dispatcher and retention pruner.

```sh
tix serve --db /var/lib/tix/tix.db --listen 127.0.0.1:8080 --ssh-listen 127.0.0.1:2222
```

```console
tix listening on 127.0.0.1:8080
tix ssh listening on 127.0.0.1:2222
```

Four flags, and no demo mode: this process serves real work.

| Flag | Default | Effect |
| --- | --- | --- |
| `--ssh-listen` | (none) | address to serve the terminal interface over SSH on |
| `--ssh-host-key` | beside the database | persisted SSH host key, generated on first run |
| `--ssh-allow-public` | off | allow a non-loopback SSH bind |
| `--ssh-idle-timeout` | `30m` | how long an SSH session may sit idle, which bounds a revoked key |

Three things to know:

- **Only the flag turns it on.** `--ssh-listen` is empty by default, and unlike `tix ssh` these four read no
  configuration key: `TIX_SSH_LISTEN` in the environment of a `tix serve` binds nothing. `ssh.trusted_proxies`
  is the one `ssh.*` key this listener does read, because no flag on either command sets it.
- **Set `--ssh-host-key` on anything but SQLite.** The default is `ssh_host_ed25519_key` beside the database
  file, generated on first run at mode 0600, so a PostgreSQL target has no default and the process refuses to
  start:

  ```console
  $ tix serve --db postgres://tix@db/tix --ssh-listen 127.0.0.1:2222
  error: invalid: a host key path is required for this target; pass --host-key
  ```

  That is exit 2. On `tix serve` the flag to pass is `--ssh-host-key`, whatever the message says. Give it a
  stable path on persistent storage either way: a host key regenerated on every restart hands every returning
  user a changed-host-key warning, which is the warning you want people to take seriously.
- **The SSH listener binds first.** A port conflict fails the process at startup, before the HTTP server
  accepts anything, rather than after it has begun answering requests.

SSH sessions drain on `--shutdown-timeout` alongside in-flight HTTP requests. A session still open when it
expires is told the server is shutting down and then closed, rather than cut silently.

### Demo mode

`--demo` is the public sandbox. Any public key is accepted: SSH requires a client to prove a key, but nothing
requires the server to have seen it before, and that proof is the whole identity here. There is no account,
password or enrolment, and `auth.signup` plays no part.

Each fingerprint gets an ephemeral tenant of its own, seeded on first connection with a demo board. The
same key connecting again gets the same tenant back, with whatever the visitor changed still in it. Two
visitors are two tenants, so the scoped query builder, the tenant predicate and, on PostgreSQL, row-level
security are all doing their real job.

A visitor holds an explicit set of scopes rather than a role: enough to work the board, edit projects and
edit workflows, and not enough to administer the tenant, mint tokens, create users, register webhooks or bulk
import.

#### Its own database

This listener faces strangers, so it takes its own target. `tix ssh --demo` refuses the zero-configuration
store:

```console
$ tix ssh --demo
error: invalid: ssh --demo refuses the database tix keeps your own work in: give the demo a database of its
own with --db
```

That is exit 2. Give it a database nothing else uses: sandboxes are created and deleted in it continuously,
and no real tenant should share that process boundary. Enrolled mode has no such refusal, because serving the
configured target is the point.

#### Expiry, and why it slides

The time to live counts from the last connection, not from creation, so someone who keeps coming back
keeps their board. A sandbox nobody has visited for the time to live is deleted with everything under it: the
delete is the store's hard delete, and every tenant-owned table cascades from `tenants(id)`.

When `--max-tenants` is reached a **new** fingerprint is refused with a message saying so. An existing
sandbox is never evicted to make room; silently deleting somebody's work to admit a stranger would be the
worst behaviour available. A fingerprint whose sandbox has already been reaped simply gets a fresh one.

The interface says, on the board and again when the session ends, that this is a sandbox and roughly how long
it survives unvisited.

### Upgrading a listener that relied on the sandbox

**Breaking change.** `tix ssh` provisioned a sandbox for any key that connected. It now serves enrolled keys
only, and refuses a key nobody enrolled.

If you were running a demo, add `--demo`:

```diff
-tix ssh --db /var/lib/tix/demo.db --listen 0.0.0.0:2222 --allow-public
+tix ssh --demo --db /var/lib/tix/demo.db --listen 0.0.0.0:2222 --allow-public
```

Or set `ssh.demo: true`, or `TIX_SSH_DEMO=true`, which is usually easier in a container.

If you were not running a demo, you were running the wrong thing and did not know: enrol the keys that should
reach the board with `tix user key add --actor <handle>` and drop the sandbox flags, which do nothing without
`--demo`.

The break is loud. An unenrolled key is refused on connection with a message naming enrolment, and nothing
fails open.

### A client that goes away without saying so

`--idle-timeout` closes a session nobody is typing at. It does not notice a session whose **client** has gone: a
closed laptop, an expired NAT entry, a dropped network. Nothing arrives and nothing closes, so that session holds
its slot against `--max-sessions` and keeps any lease it was carrying until the idle timeout finally expires. On
a demo whose whole argument is that a lease returns work when a worker dies, a zombie session sitting on a claim
is precisely the wrong demonstration.

So the listener asks. Every `--keepalive-interval` it sends the request every SSH client answers, and after
`--keepalive-max-missed` unanswered ones it closes the connection rather than the session, because a write to a
vanished client blocks until TCP gives up. The defaults notice in about two minutes, which is the length of a
seeded lease rather than the length of the idle timeout.

The two are independent by construction. A keepalive is traffic, and so is its reply, so an idle clock fed by
traffic would be reset by the very mechanism meant to detect an absent client. The idle clock is fed by the key
and mouse messages the interface receives instead, which no protocol traffic produces: keepalives refresh the
transport's own deadlines and move nothing that decides idleness.

### Connections that have not signed in

A connection has 20 seconds from accept to a proved key; one that has not authenticated by then is closed,
whatever it sends. At most 10 connections from one source address, and 100 in all, may be in that state at
once. A connection over either cap is closed before the listener greets it, and the refusal is logged with
its source. A connection stops counting the moment it authenticates, so these caps never limit how many
people behind one address are signed in; `--max-sessions-per-key` and `--max-sessions` do that.

### Caps on live sessions

`--rate-per-hour` counts connections from one source address over an hour. It says nothing about how many are
still open, so one key can hold fifty sessions at once, each a program with its own event subscription, without
ever exceeding its allowance. `--max-sessions-per-key` and `--max-sessions` cap that.

A session over either cap is refused on the session's standard error, before any board is drawn, with a message
naming the limit:

```console
$ ssh -p 2222 visitor@localhost
tix: this key is at its limit of 3 concurrent sessions; close one and reconnect
```

The cap is taken before the key is looked up at all, and the wording does not depend on the key, so a refusal
cannot tell a stranger whether this listener had seen theirs before.

### The non-loopback bind guard

Like `tix serve`, binding anything other than loopback needs an explicit choice:

```console
$ tix ssh --db /var/lib/tix/demo.db --listen 0.0.0.0:2222
error: invalid: refusing to bind non-loopback address "0.0.0.0:2222" without tls: configure a certificate and
key, or pass the explicit insecure opt-out
```

Pass `--allow-public` when that is what you want. SSH encrypts its own transport, so unlike `tix serve` there is
no certificate to configure; the guard exists so a demo is never exposed by accident.

### Colour

Whether a session is drawn in colour is decided from what the client said, not from the server's own terminal:
`NO_COLOR` or `TIX_NO_COLOR` set to a non-empty value, a `TERM` of `dumb`, or a session that names no terminal
type all get a monochrome board. Everything else gets colour, at ANSI-16, which is the whole palette the
interface uses.

Each session resolves this from its own client. A client on a terminal that cannot show colour gets none,
whatever any other session connected before it is using.

### Port 22

Binding port 22 for a bare `ssh tix.example.com` is left to the deployment. tix binds 2222 and does not ask
for the privilege to bind a low port. Put one of these in front:

```sh
# iptables
iptables -t nat -A PREROUTING -p tcp --dport 22 -j REDIRECT --to-port 2222

# systemd socket activation, or simply
# AmbientCapabilities=CAP_NET_BIND_SERVICE in the unit, with --listen 0.0.0.0:22 --allow-public
```

If the host already runs a real sshd on 22, give tix its own address or leave it on 2222.

## Live connections

A running server holds two kinds of live connection: browsers and API clients on the event stream, and
terminal sessions over SSH. `tix connection` shows them and ends them.

```sh
tix connection ls
tix connection kill 01JB2K3M4N5P6Q7R8S9T
```

Both need `tenant.admin`. The same two operations are on the API at `GET /api/v1/connections` and `DELETE
/api/v1/connections/{id}`, and in the web interface at `/admin/connections`.

For how many servers there are rather than what one of them is holding, see `tix status`, which reads the
registry in the database and so answers for every server rather than for the one you asked.

### The view is one server's, not the database's

The registry is in memory, per process. A connection lives in exactly one server, and you query the server
holding it.

Pointing the command at the database does not work. `tix connection ls --db <file>` is a separate process
with its own empty registry, so it reports zero while sessions are live:

```console
$ tix connection ls --db /var/lib/tix/tix.db
answered by AMGUL-555b237f; this view covers this server only
Server AMGUL-555b237f, holding 0 connections in total.
No results.
```

Ask the server instead:

```console
$ tix connection ls --server https://tix.example.com --token "$TIX_TOKEN"
answered by AMGUL-e67c6b0a; this view covers this server only
Server AMGUL-e67c6b0a, holding 2 connections in total.
┌────────────────────────────┬─────────┬───────┬───────────┬──────────────────┬──────────────────────┐
│ ID                         │ SURFACE │ ACTOR │ FROM      │ SINCE            │ KEY                  │
├────────────────────────────┼─────────┼───────┼───────────┼──────────────────┼──────────────────────┤
│ 01M34EAF2S6B0AGD9JRW3C2A4N │ ssh     │ ada   │ 127.0.0.1 │ 2026-09-22 14:34 │ SHA256:PvO4MBAgUf... │
└────────────────────────────┴─────────┴───────┴───────────┴──────────────────┴──────────────────────┘
```

Every answer names the server that gave it and says the view covers that server only. Run several servers
against one database and you get a partial view from each, which is why every answer carries that line.
Nothing is stored: a restart empties the registry, because the connections are gone too.

`SURFACE` is `events` for an event-stream connection and `ssh` for a terminal session. `KEY` is the
fingerprint that opened an SSH session, and is empty for anything else.

### Counts

The per-surface counts are your tenant's. The process total covers every connection the server holds and
carries no breakdown by tenant, actor or address, because "this server is holding 240 connections" is
capacity information an operator needs and says nothing about who anybody else is.

```console
$ tix connection ls --server https://tix.example.com --token "$TIX_TOKEN" -o json
{
  "server_id": "01M3KW3X9Y85G1W4W1ZPBHSAN2",
  "connections": [ ... ],
  "counts": {"events": 0, "ssh": 1, "tenant": 1, "process": 2}
}
```

A connection belonging to another tenant is absent from the list and from the tenant counts, and its
identifier is reported as not found rather than as forbidden.

`server_id` is the identifier that server registered under, so it is the same one `tix status` lists and
the two views join on it. A command that opened the database directly has no registration to inherit and
reports a host-derived name instead, which is correct: there is no server for it to be part of.

### Ending is not revocation

These are two different controls and neither substitutes for the other:

- **Revoking a key stops the NEXT connection.** `tix user key rm ID` stops the key authenticating at once.
  The session it is already holding is closed at the next recheck, within 30 seconds.
- **Ending a connection stops THIS one.** `tix connection kill ID` closes the socket now. It takes nothing
  away: the holder may reconnect immediately with credentials that are still valid.

The command says so:

```console
$ tix connection kill 01JB2K3M4N5P6Q7R8S9T
ending is not revocation; the holder may reconnect
┌────────────────────────────┬────────┬──────┬───────┐
│ REF                        │ STATUS │ CODE │ ERROR │
├────────────────────────────┼────────┼──────┼───────┤
│ 01M34EAF2S6B0AGD9JRW3C2A4N │ ok     │      │       │
└────────────────────────────┴────────┴──────┴───────┘
```

To get somebody off and keep them off, do both: revoke the key or the token, then end the connections it is
holding. An identifier this server does not hold is exit 3:

```console
$ tix connection kill 01JB2K3M4N5P6Q7R8S9T
error: not_found: no live connection "01JB2K3M4N5P6Q7R8S9T" on this server
```

Ending is audited. The audit entry names the actor ended, the surface and the caller, and it commits before
the connection closes: a record of a cut that did not happen is a smaller problem than a cut with no record.

## Related

- [api.md](api.md) for routes, errors and the event protocol
- [scaling.md](scaling.md) for when one process stops being enough
- [tenancy.md](tenancy.md) for hostname to tenant mapping
- [agents.md](agents.md) for the lease behaviour the demo board shows off
- [configuration.md](configuration.md) for the `ssh.*` keys and the layer order
