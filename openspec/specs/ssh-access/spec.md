# ssh-access Specification

## Purpose

Serves the terminal interface over SSH from the tix process itself, with its own identity, authorization and capacity rules.

## Requirements

### Requirement: SSH listener for the terminal interface

The ssh command SHALL serve the terminal interface over SSH from the tix process itself, without requiring a
system SSH daemon, a system user account or a login shell. It SHALL bind a loopback address and port 2222 by
default.

#### Scenario: A client lands on a board

- **WHEN** an SSH client connects with a public key and requests a pseudo-terminal
- **THEN** the terminal interface is drawn over the session and responds to the keys it responds to locally

#### Scenario: No pseudo-terminal

- **WHEN** an SSH client connects without requesting a pseudo-terminal
- **THEN** the session is refused with a message naming the missing terminal

### Requirement: The key fingerprint is the identity

The listener SHALL resolve a proven public key's fingerprint to the actor the session runs as, and SHALL
require a public key: no password and no other credential SHALL authenticate a session.

In demo mode the listener SHALL accept any key without it having been registered beforehand. Otherwise the
listener SHALL accept only a fingerprint enrolled against an actor and not revoked, and SHALL refuse any
other key.

#### Scenario: An unknown key is accepted

- **WHEN** the listener runs in demo mode and a client connects with a public key it has never seen
- **THEN** the connection is authenticated and a session begins

#### Scenario: An unknown key is refused when serving enrolled keys

- **WHEN** the listener is not in demo mode and a client connects with a fingerprint that is not enrolled
- **THEN** the connection is refused, and the refusal does not reveal whether any tenant exists

#### Scenario: A revoked key is refused

- **WHEN** a client connects with a fingerprint that was enrolled and has since been revoked
- **THEN** the connection is refused

#### Scenario: A password is not a credential

- **WHEN** a client attempts to authenticate without a public key
- **THEN** the connection is refused

### Requirement: An ephemeral tenant per fingerprint

The listener SHALL give each distinct key fingerprint its own tenant, seeded on first connection with demo
content through the same import path a hand-written snapshot uses. A fingerprint that has connected before
SHALL be returned to its existing tenant rather than given a new one.

#### Scenario: First connection

- **WHEN** a fingerprint connects for the first time
- **THEN** a tenant is created for it and seeded with a project and tasks, and the session opens on that board

#### Scenario: Return connection

- **WHEN** a fingerprint that has connected before connects again
- **THEN** the session opens on the same tenant, including every change made in earlier sessions, and nothing is
  reseeded

#### Scenario: Two fingerprints are two tenants

- **WHEN** two different keys connect
- **THEN** each session runs in its own tenant, and neither can read, list or address anything belonging to the
  other

### Requirement: Session isolation under concurrency

Each connection SHALL build its own actor, context and model. No state that carries a tenant SHALL be shared
between concurrent sessions.

#### Scenario: Concurrent sessions

- **WHEN** many sessions under different fingerprints run at once and each writes a task only it could write
- **THEN** every session's listing contains only its own tasks

#### Scenario: Addressing another tenant's row

- **WHEN** a session names a task identifier belonging to another tenant
- **THEN** the operation reports not found rather than returning the row

### Requirement: Visitor authority is an explicit scope grant

A visitor SHALL hold an explicit set of scopes rather than a named role. The grant SHALL include the scopes
needed to work tasks, projects and workflows, and SHALL exclude the scopes that administer the tenant, mint
credentials, create users, register webhooks, run external sync or bulk import.

#### Scenario: Working the board

- **WHEN** a visitor creates a task, transitions it, claims it, or edits a project or workflow
- **THEN** the operation is permitted

#### Scenario: Reaching outside the sandbox

- **WHEN** a visitor attempts to administer the tenant, create a token, create a user, register a webhook or
  import a snapshot
- **THEN** the operation is refused

### Requirement: Expiry slides from the last connection

Each tenant the listener owns SHALL carry a last-seen time, updated on every successful connection. A
background reaper SHALL delete a tenant not seen within a configurable time to live, together with every row
belonging to it. It SHALL NOT delete a tenant the listener does not own.

#### Scenario: A returning visitor keeps their board

- **WHEN** a visitor connects, and connects again before the time to live elapses
- **THEN** the tenant survives, measured from the later connection, not from its creation

#### Scenario: An abandoned sandbox is deleted

- **WHEN** a tenant has not been connected to for the time to live
- **THEN** it is deleted and no task, project, actor or workflow belonging to it remains

#### Scenario: A reaped fingerprint returns

- **WHEN** a fingerprint whose tenant was deleted connects again
- **THEN** a fresh seeded tenant is created for it and the connection succeeds

#### Scenario: Other tenants are untouched

- **WHEN** the reaper runs against a database that also holds tenants the listener did not create
- **THEN** those tenants are left alone regardless of age

### Requirement: Caps on tenants and tasks

The listener SHALL refuse to create a tenant once a configurable number are live, and SHALL refuse to create a
task once a tenant holds a configurable number. A refusal SHALL name the limit. An existing tenant SHALL NEVER
be deleted to admit a new fingerprint.

#### Scenario: The listener is full

- **WHEN** a new fingerprint connects while the tenant cap is reached
- **THEN** the connection is refused with a message explaining that the demo is full and that sandboxes expire
  on their own

#### Scenario: An existing visitor at the cap

- **WHEN** a fingerprint that already owns a tenant connects while the cap is reached
- **THEN** the session opens normally on its own tenant

#### Scenario: A full sandbox

- **WHEN** a visitor creates a task in a tenant already holding the task cap
- **THEN** the creation is refused with a message naming the limit, and existing tasks are unaffected

### Requirement: Connection rate limiting

The listener SHALL limit connection attempts per source address, allowing a configurable burst and refilling at
a configurable rate. The memory it uses for this SHALL be bounded.

#### Scenario: A source exceeds its allowance

- **WHEN** one source address exceeds its burst within the refill window
- **THEN** further connections from that address are refused until the allowance refills

#### Scenario: Other sources are unaffected

- **WHEN** one source address is being refused
- **THEN** a different source address connects normally

### Requirement: Persisted host key

The listener SHALL load a host key from a configurable path, generating one on first run with permissions
readable only by its owner. On a key file readable by anyone else it SHALL narrow the mode back to 0600,
report that it did so, and continue; it SHALL refuse to start only when it cannot establish that mode.

#### Scenario: First run

- **WHEN** the listener starts and no host key exists at the configured path
- **THEN** a key is generated, written at mode 0600, and reused unchanged on every later start

#### Scenario: A loose host key

- **WHEN** the host key file is readable by anyone but its owner
- **THEN** the listener narrows it to 0600, logs a warning naming the mode it found, and starts with the
  same key

#### Scenario: A host key that cannot be narrowed

- **WHEN** the host key file is readable by anyone but its owner and the mode cannot be changed
- **THEN** the listener refuses to start and names the file and its mode

### Requirement: Bind and target safety

The listener SHALL refuse to bind a non-loopback address unless an explicit opt-out is supplied.

In demo mode the listener SHALL refuse to run against the zero-configuration database and SHALL require a
database target of its own, because a listener that provisions a tenant for any stranger must not share a
store with real work. When serving enrolled keys the listener SHALL accept the configured target like any
other command, because serving the real store is the purpose.

#### Scenario: Public bind without the opt-out

- **WHEN** a non-loopback listen address is configured without the explicit opt-out
- **THEN** the listener refuses to start and explains that the choice must be explicit

#### Scenario: No database named

- **WHEN** the listener is started in demo mode without a database or server being named anywhere
- **THEN** it refuses to start, explaining that the zero-configuration store holds real work and that demo
  mode needs a database of its own

#### Scenario: Enrolled mode against the configured target

- **WHEN** the listener is started without demo mode and without an explicit database
- **THEN** it opens the configured target like any other command

### Requirement: The visitor is told the board is temporary

The interface SHALL tell a visitor, unobtrusively, that the board is a demo sandbox and roughly how long it
survives unvisited.

#### Scenario: A visitor reads the notice

- **WHEN** a session opens on a freshly seeded tenant
- **THEN** the board carries a row saying that it is a demo sandbox owned by the visitor's key and naming the
  time to live

#### Scenario: The session ends

- **WHEN** a visitor leaves the interface
- **THEN** a single line repeats that the sandbox is keyed to their SSH key and how long it survives unvisited

### Requirement: Colour follows what the client said

The listener SHALL decide whether a session is drawn in colour from the session environment rather than from a
probe of its output stream, which is a network stream and never a terminal device. A client declaring no colour
or a dumb terminal SHALL get a monochrome board.

#### Scenario: A colour terminal

- **WHEN** a session requests a pseudo-terminal whose type is a colour terminal and sets no opt-out
- **THEN** the board is drawn in colour

#### Scenario: The client opts out

- **WHEN** a session carries NO_COLOR or the tix-scoped spelling set to a non-empty value
- **THEN** the board is drawn without colour

#### Scenario: A dumb or unnamed terminal

- **WHEN** a session names a dumb terminal, or names no terminal type at all
- **THEN** the board is drawn without colour

### Requirement: Every listener setting is a configuration key

Every setting of the listener SHALL be a configuration key with a generated environment variable, in addition to
its flag, and SHALL follow the documented layer order: flag, environment, `.env`, configuration file, default. A
flag the operator did not give SHALL NOT outrank a configured value. A duration SHALL be expressed as a duration
rather than as a string or a count of seconds. A value that cannot be used SHALL be refused at startup, naming
the key.

#### Scenario: Configured and not flagged

- **WHEN** the listener's address, limits and timeouts are set in a configuration file and no flag names them
- **THEN** the listener runs with those values

#### Scenario: An environment variable beats the file

- **WHEN** a key is set both in the configuration file and in the matching `TIX_SSH_*` variable
- **THEN** the variable's value is used

#### Scenario: A flag beats everything

- **WHEN** a key is set in the environment and the matching flag is also given
- **THEN** the flag's value is used, and keys whose flags were not given keep their configured values

#### Scenario: A value that cannot be used

- **WHEN** a negative window, a negative cap, or a per-key session cap above the listener's own cap is configured
- **THEN** the process refuses to start and names the offending key

### Requirement: A client that has gone is detected

The listener SHALL send a keepalive request to each session's client at a configurable interval, and SHALL close
the connection once a configurable number of them go unanswered. Keepalive traffic SHALL NOT count as activity
for the idle timeout. The defaults SHALL detect an absent client in appreciably less time than the idle timeout.

#### Scenario: The client vanishes without disconnecting

- **WHEN** a session's client stops answering without closing the connection
- **THEN** the connection is closed after the configured number of unanswered keepalives, releasing its session
  slot and any lease it held

#### Scenario: Keepalives do not keep an idle session alive

- **WHEN** a client answers every keepalive but nobody types for the idle timeout
- **THEN** the session is closed, because idleness is measured from the input the interface received and never
  from traffic

#### Scenario: A live client is left alone

- **WHEN** a client answers its keepalives
- **THEN** the session continues

### Requirement: Caps on concurrent sessions

The listener SHALL cap how many sessions one key holds at once and how many the listener holds in total, both
configurable. A session over either cap SHALL be refused with a message the client can read that names the
limit. The refusal SHALL NOT differ according to whether the key has been seen before.

#### Scenario: One key opens too many sessions

- **WHEN** a key already holding its limit of sessions opens another
- **THEN** the session is refused, on the session's error stream, with a message naming the limit, and the
  existing sessions are unaffected

#### Scenario: The listener is at its total

- **WHEN** the listener holds its limit of sessions and any key connects
- **THEN** the session is refused with a message naming that limit

#### Scenario: A refusal tells a stranger nothing

- **WHEN** a full listener refuses a key it has a sandbox for and a key it has never seen
- **THEN** both refusals are identical, and neither required a lookup to produce

### Requirement: Only a resolved identity occupies listener capacity

The SSH listener SHALL NOT let a key it has not resolved to an actor occupy a share of the listener-wide
session cap. A session slot SHALL be taken only after the presented fingerprint has been resolved to the
actor the session runs as.

The capacity refusal SHALL be decided before the fingerprint is looked up, so that a listener with no slot
left refuses every key at the same point in the exchange, with the same message, having done the same work.

#### Scenario: A stranger mid-lookup does not hold the last slot

- **WHEN** a key that is not enrolled has authenticated and is still being looked up on a listener whose
  session cap is one, and an enrolled key then opens a session
- **THEN** the enrolled session is served, and the unenrolled key is refused holding no slot

#### Scenario: A full listener answers an enrolled and an unenrolled key alike

- **WHEN** the listener is at its session cap and a key opens a session
- **THEN** it is refused for capacity before the fingerprint is looked up, whether or not that fingerprint
  is enrolled

#### Scenario: The cap still refuses an enrolled key it cannot serve

- **WHEN** the listener is at its session cap because enrolled sessions are holding every slot, and another
  enrolled key opens a session
- **THEN** that session is refused with the capacity message

#### Scenario: A demo key is refused nothing between the two steps

- **WHEN** the listener runs in demo mode, where every key resolves to a sandbox of its own
- **THEN** a key that passed the capacity check is given a session slot

### Requirement: Enrolling a public key against an actor

A public key SHALL be enrollable against an actor in a tenant, recording its fingerprint, the key itself and
an optional label. A fingerprint SHALL be unique within a tenant. Enrolment, listing and revocation SHALL be
reachable from the command line, the HTTP API and the web interface.

#### Scenario: A key is enrolled

- **WHEN** a public key is enrolled against an actor
- **THEN** its fingerprint is recorded against that actor in that tenant, and the fingerprint reported matches
  the one an SSH client prints for the same key

#### Scenario: The same key twice in one tenant

- **WHEN** a fingerprint already enrolled in a tenant is enrolled again in that tenant
- **THEN** the request is refused as a conflict

#### Scenario: The same key in two tenants

- **WHEN** a fingerprint enrolled in one tenant is enrolled against an actor in a second tenant
- **THEN** both enrolments exist, each scoped to its own tenant

#### Scenario: Input that is not a public key

- **WHEN** enrolment is given text that is not an SSH public key
- **THEN** it is refused with a message naming the expected format, and nothing is recorded

### Requirement: Revoking an enrolled key

An enrolled key SHALL be revocable, after which it SHALL NOT authenticate. Sessions the key already holds
SHALL be closed at the listener's next recheck of their standing.

#### Scenario: A revoked key cannot reconnect

- **WHEN** a key is revoked and its holder connects again
- **THEN** the connection is refused

#### Scenario: Revocation is visible

- **WHEN** enrolled keys are listed after a revocation
- **THEN** the revoked key is reported as revoked rather than omitted

#### Scenario: A session the key holds is closed

- **GIVEN** an open session of a key
- **WHEN** the key is revoked
- **THEN** the session is closed within one recheck interval

### Requirement: The username selects the tenant

When a fingerprint is enrolled in more than one tenant, the SSH username SHALL select which. A neutral
default username SHALL mean "the only tenant this key is enrolled in", and SHALL be ambiguous when there is
more than one.

#### Scenario: Enrolled in one tenant

- **WHEN** a fingerprint enrolled in exactly one tenant connects with the neutral default username
- **THEN** the session opens in that tenant

#### Scenario: Enrolled in several, tenant named

- **WHEN** a fingerprint enrolled in several tenants connects with a username naming one of them
- **THEN** the session opens in the named tenant

#### Scenario: Enrolled in several, tenant not named

- **WHEN** a fingerprint enrolled in several tenants connects with the neutral default username
- **THEN** the connection is refused with a message naming the tenant keys that may be used as the username,
  and no tenant is chosen on the holder's behalf

#### Scenario: Username names a tenant the key is not enrolled in

- **WHEN** a client connects with a username naming a tenant its fingerprint is not enrolled in
- **THEN** the connection is refused

### Requirement: Enrolled keys are tenant-scoped data

An enrolled key SHALL belong to exactly one tenant and SHALL NOT be readable, listable or addressable from
another tenant through any surface, including when the underlying engine enforces row-level security.

#### Scenario: Another tenant cannot read a key

- **WHEN** a caller scoped to one tenant lists or addresses enrolled keys belonging to another
- **THEN** nothing belonging to the other tenant is returned

### Requirement: Serving the web interface and SSH from one process

The serve command SHALL accept an optional SSH listen address and, when one is given, SHALL run the SSH
listener alongside the HTTP server in the same process, over the same database, under the same shutdown. No
SSH listener SHALL be started unless an address is given.

#### Scenario: Both listeners run

- **WHEN** the serve command is given an SSH listen address
- **THEN** the HTTP server and the SSH listener both accept connections, and a change made over one is visible
  to the other

#### Scenario: No address given

- **WHEN** the serve command is run without an SSH listen address
- **THEN** no SSH listener is started and no SSH port is bound

#### Scenario: The SSH port is unavailable

- **WHEN** the configured SSH listen address is already in use
- **THEN** the process fails at startup, before the HTTP server begins accepting requests

#### Scenario: Shutdown drains both

- **WHEN** the process is asked to shut down while an SSH session and an HTTP request are both in flight
- **THEN** both are given the shutdown timeout to finish, and an SSH session still open when it expires is
  closed with a message

### Requirement: Colour depth follows each session's own client

Each session SHALL resolve its colour depth from its own client's terminal, and one session's terminal SHALL
NOT determine how another session renders. A client whose terminal cannot show colour SHALL NOT be sent
colour, whatever any other session is using.

#### Scenario: A colour client and a plain one, at once

- **WHEN** a client on a colour terminal and a client on a terminal that cannot show colour hold sessions at
  the same time
- **THEN** the colour client is sent colour and the plain client is sent none

#### Scenario: Depths that differ beyond the palette in use

- **WHEN** two clients at different colour depths hold sessions at the same time and a colour outside the
  interface's own palette is rendered
- **THEN** each session renders that colour at its own client's depth

### Requirement: Only a canonical public key is stored

Enrolment SHALL parse the submitted text as an SSH public key and SHALL store the canonical form of the
parsed key, never the submitted bytes. The recorded fingerprint SHALL be derived from the parsed key. No
comment accompanying the submission SHALL be stored.

#### Scenario: A comment is not stored

- **WHEN** a key is enrolled from a line ending in a comment, as ssh-keygen writes it
- **THEN** the enrolment succeeds and the stored key is the key alone, without the comment

#### Scenario: Two spellings of one key are one identity

- **WHEN** the same key is enrolled twice in a tenant, differing only in comment or surrounding whitespace
- **THEN** the second enrolment is refused as a conflict, because both resolve to the same fingerprint

#### Scenario: Trailing content is refused

- **WHEN** enrolment is given text carrying more than one key, or content after the key that is not a comment
- **THEN** it is refused and nothing is recorded

### Requirement: A key submitted with authorized_keys options is refused

A submission carrying authorized_keys options, such as a command directive or a restriction, SHALL be
refused rather than accepted with the options discarded. Silently dropping a directive would leave the
submitter believing they had applied a restriction that does not exist, which is a worse outcome than
refusing the submission and saying so.

#### Scenario: Options are refused, not quietly dropped

- **WHEN** enrolment is given an authorized_keys line carrying options such as a command directive
- **THEN** it is refused, the message says options are not supported, and nothing is recorded

### Requirement: Enrolment cannot grant authority the caller lacks

An actor SHALL enrol and revoke its own keys. Enrolling a key against another actor SHALL require authority
over that actor within the tenant. Enrolment SHALL NOT be a path to an actor, a tenant or a role the caller
could not otherwise reach.

#### Scenario: Enrolling against another actor without authority

- **WHEN** an actor without authority over other actors enrols a key against a different actor
- **THEN** the request is refused and no key is recorded

#### Scenario: Enrolment does not cross the tenant boundary

- **WHEN** an administrator of one tenant enrols a key naming an actor of another tenant
- **THEN** the request is refused, and the key does not authenticate into the other tenant

#### Scenario: A key inherits no authority of its own

- **WHEN** a key enrolled against an actor is used to open a session
- **THEN** the session holds exactly the authority that actor holds, and the key grants nothing beyond it

### Requirement: Refusals disclose nothing about what exists

A refused connection SHALL NOT reveal whether a tenant exists, whether a fingerprint is enrolled anywhere, or
which actor a key belongs to. Only a caller whose key is already enrolled in the tenants named SHALL be told
about them.

#### Scenario: An unenrolled key learns nothing

- **WHEN** a key that is enrolled nowhere connects naming a tenant that exists, and again naming one that does
  not
- **THEN** both connections are refused the same way, and neither response distinguishes the two cases

#### Scenario: The ambiguity message names only the caller's own tenants

- **WHEN** a fingerprint enrolled in several tenants is refused for ambiguity
- **THEN** the message names only tenants that fingerprint is enrolled in, and no others

### Requirement: The cross-tenant lookup is narrowed before anything else happens

Resolution by fingerprint across tenants SHALL be the only unscoped access to enrolled keys, SHALL be confined
to the authentication path, and SHALL produce a single tenant scope before any further work is done. No
session SHALL run without a tenant scope.

#### Scenario: Ambiguity does not open a session

- **WHEN** a fingerprint resolves to enrolments in more than one tenant and no tenant is named
- **THEN** no session is opened, no tenant is entered, and no record other than the refusal is written

#### Scenario: Recording use is not a trust decision

- **WHEN** recording that a key was used fails
- **THEN** the outcome of the authentication is unchanged by that failure

### Requirement: The listener believes a forwarded client address only from a trusted proxy

The listener SHALL read a PROXY protocol header from a connection only when the transport peer address is
matched by `ssh.trusted_proxies`. For any other peer the listener SHALL consume nothing from the stream
and SHALL report the transport peer address as the client address.

The transport peer address SHALL be the address the operating system reports, which a client cannot
choose. Trust SHALL NOT be derived from anything the connection carries.

#### Scenario: An untrusted peer sends a PROXY header

- **WHEN** a client whose address is not listed connects and prepends a well-formed PROXY header naming
  another address
- **THEN** the header is not parsed, the reported client address is the client's own transport address,
  and the bytes it sent are delivered to the SSH transport as ordinary input

#### Scenario: No trusted proxies are configured

- **WHEN** `ssh.trusted_proxies` is unset or empty and any client connects
- **THEN** no header is read and every reported client address is the transport peer address

#### Scenario: A trusted proxy speaks for a client

- **WHEN** a peer matched by `ssh.trusted_proxies` connects and sends a PROXY header naming a client
- **THEN** the reported client address is the one the header names

### Requirement: The resolved address is what every reader sees

The listener SHALL resolve the client address before any component reads it, including the connection
callback that applies the per-source rate limit.

The rate limiter, the recorded session `Remote` and every log line naming a source SHALL report the
resolved address.

#### Scenario: The rate limiter counts clients, not the proxy

- **WHEN** two clients reach the listener through one trusted proxy and each opens connections
- **THEN** each is limited against its own allowance, and neither consumes the other's

#### Scenario: The session record names the client

- **WHEN** a session is established through a trusted proxy
- **THEN** the recorded `Remote` is the client's address and not the proxy's

### Requirement: Both PROXY protocol versions are accepted

The listener SHALL accept version 1 and version 2 headers, distinguishing them by their leading bytes.

#### Scenario: A version 1 header

- **WHEN** a trusted proxy sends a v1 text header naming a TCP4 or TCP6 client
- **THEN** the named address is the reported client address

#### Scenario: A version 2 header

- **WHEN** a trusted proxy sends a v2 binary header with the PROXY command and an AF_INET or AF_INET6
  address block
- **THEN** the named address is the reported client address

#### Scenario: The proxy speaks for itself

- **WHEN** a trusted proxy sends a v1 `UNKNOWN` header, a v2 `LOCAL` command, or a v2 `PROXY` command whose
  address family names no IP, such as `AF_UNSPEC` or `AF_UNIX`
- **THEN** the reported client address is the proxy's own transport address

### Requirement: A trusted proxy that sends no valid header is refused

The listener SHALL close a connection from a trusted proxy that does not begin with a valid PROXY header,
and SHALL NOT fall back to the transport peer address.

The listener SHALL apply a deadline to reading the header and SHALL close a connection that does not
complete one within it.

#### Scenario: A malformed header from a trusted proxy

- **WHEN** a peer matched by `ssh.trusted_proxies` sends bytes that are not a valid PROXY header
- **THEN** the connection is closed and no session begins

#### Scenario: A trusted proxy stalls

- **WHEN** a peer matched by `ssh.trusted_proxies` connects and sends nothing
- **THEN** the connection is closed once the deadline passes, and no other pending connection is delayed
  by it

### Requirement: The trusted proxy list is configured for SSH in its own right

The configuration SHALL accept `ssh.trusted_proxies`, a list of IP addresses and CIDR blocks, settable by
`TIX_SSH_TRUSTED_PROXIES` like every other key.

`server.trusted_proxies` SHALL NOT be consulted by the SSH listener.

A malformed entry SHALL be refused at configuration load, naming `ssh.trusted_proxies`.

#### Scenario: The HTTP list does not grant SSH trust

- **WHEN** `server.trusted_proxies` names an address and `ssh.trusted_proxies` is empty
- **THEN** that address is not trusted by the SSH listener

#### Scenario: A malformed entry

- **WHEN** `ssh.trusted_proxies` contains a value that is neither an IP address nor a CIDR block
- **THEN** startup fails, naming `ssh.trusted_proxies` and the offending value

### Requirement: A second factor on the SSH surface

When a tenant requires a second factor for SSH, `tix ssh` SHALL request a TOTP
or recovery code after the public key has been accepted and before any tenant
data is drawn.

Ordering matters: the key is proved first, so a key nobody enrolled is refused
without a prompt being drawn and without revealing that an account exists.

A public key is a single factor, not a second one. An SSH session authenticated
by key alone satisfies no second-factor requirement.

#### Scenario: Key accepted, code requested

- **WHEN** an enrolled user connects over SSH to a tenant requiring a factor for SSH
- **THEN** the key is verified, a code is requested, and the board is drawn only after the code is accepted

#### Scenario: An unenrolled key is refused before any prompt

- **WHEN** a key nobody has enrolled connects
- **THEN** the connection is refused without a code prompt being drawn

#### Scenario: SSH not required

- **WHEN** a tenant requires a factor for the browser but not for SSH
- **THEN** an SSH session with an enrolled key reaches the board with no code requested

#### Scenario: A failed code ends the session

- **WHEN** the code prompt is answered incorrectly beyond the permitted attempts
- **THEN** the session is closed and no tenant data has been drawn

### Requirement: An SSH session may name the board it opens

The listener SHALL read the session's command as a registered interface and its arguments, as a
hosted command, or, when the only word is neither, as the key of a project to open, so that a client
can land on a board rather than on the project list. This is the SSH equivalent of `--project` on the
local interface.

#### Scenario: A client names a board

- **WHEN** an SSH client connects with a public key, requests a pseudo-terminal
  and sends a project key as the command
- **THEN** the session opens on that project's board rather than the project list

#### Scenario: A client names nothing

- **WHEN** an SSH client connects without a command
- **THEN** a hosted session opens the start menu and a sandbox session opens its seeded board

#### Scenario: A client sends something that is not a project key

- **WHEN** the command is longer than a project key may be, carries characters a project key may not
  carry, or is several words led by neither a registered interface nor a hosted command
- **THEN** the session is refused before the interface is built, with a message naming every
  registered interface and saying commands such as `task ls` run too

#### Scenario: A client reaches for a shell

- **WHEN** the command is `sh -c id` or `bash`
- **THEN** the session is refused with a message saying the listener serves tix rather than a shell

### Requirement: A board named over SSH is opened as the session's own actor

The project SHALL be opened as the session's own actor, through the same
service and the same scopes the project list would have used, so naming a
project reaches nothing that choosing it from the list would not have reached.

#### Scenario: A client names a project it cannot reach

- **WHEN** the command is a well formed project key that this actor cannot open
- **THEN** the session opens on the project list carrying the reason, rather
  than being refused

### Requirement: The board interface opens any project key over SSH

`board KEY` SHALL open any project key, including one spelled like a registered interface.

#### Scenario: A client names a board through the board interface

- **WHEN** the command is `board watch`
- **THEN** the session opens on the board of the project keyed `watch`

### Requirement: SSH interfaces come from one registry

The interfaces an SSH session can host SHALL be listed once. Every registered interface SHALL have
a command launcher on the listener, a row on the start menu and a usage line in the refusal
message, and the registered names SHALL be reserved as command words, compared without regard to
case.

#### Scenario: A registered interface without a launcher

- **WHEN** an interface is registered and the listener has no launcher for it
- **THEN** the parity test fails

#### Scenario: A project spelled like an interface

- **GIVEN** a project keyed `watch`
- **WHEN** the command is `watch`
- **THEN** the session streams events, and `board watch` is how the project is opened

### Requirement: Watch over SSH

The `watch` command SHALL stream the event lines `tix watch` prints, as the session's actor and in
its tenant, through the same `Subscribe` permission check. It SHALL take project keys as
arguments and the `--project`, `--type`, `--actor`, `--since`, `--limit` and `-o ndjson` options,
resolving each project through the project read check before the stream starts.

#### Scenario: A project the actor cannot read

- **WHEN** the command is `watch secret` and the actor cannot read project `secret`
- **THEN** the session is refused with the reason and no subscription is opened

### Requirement: Watch over SSH colours only a terminal and ends only when stopped

The `watch` command SHALL write no escape codes without a pseudo-terminal, and colour with one whose
terminal type takes colour. It SHALL end on ctrl-c from a pseudo-terminal, client disconnect, the
keepalive limit, an administrator ending the connection and server shutdown, and SHALL NOT be closed
for idleness.

#### Scenario: Piped watch

- **WHEN** a client runs `ssh tix@host watch | grep claimed` without a pseudo-terminal
- **THEN** each committed event arrives as one plain line ending in a newline

#### Scenario: Watch in a terminal

- **WHEN** a client runs `ssh -t tix@host watch`
- **THEN** lines are coloured and ctrl-c ends the session with exit status zero

#### Scenario: Shutdown

- **WHEN** the server drains past its deadline while a watch is streaming
- **THEN** the client is told the server is shutting down and the session ends

### Requirement: SSH keys stay enrolled per tenant actor

An SSH key SHALL be enrolled against one tenant's actor and SHALL open only that tenant. A person MAY enrol their own key in every tenant they belong to in one command, which SHALL write one enrolment per tenant, each audited in its tenant.

#### Scenario: Key enrolled in all of a person's tenants

- **WHEN** a member of HO and `test` enrols their key with the all-tenants option
- **THEN** the key is enrolled in both, and connecting with username `test` opens `test`

#### Scenario: A token without account:read

- **WHEN** a token carrying `*` but not `account:read` asks to enrol a key in all of its owner's tenants
- **THEN** it is refused as forbidden and nothing is written in any tenant

#### Scenario: A tenant where the person may not enrol keys

- **WHEN** a person enrols their key in all tenants and their role in one of them may not enrol keys
- **THEN** that tenant is passed over and the others are enrolled

#### Scenario: Removal from a tenant revokes its keys

- **WHEN** a person is removed from `test`
- **THEN** their keys enrolled in `test` are revoked and their keys in HO keep working

### Requirement: The terminal interface over SSH names the tenant username

A terminal interface session reached over SSH SHALL list the person's memberships in its tenant view, and SHALL answer the choice of another tenant with the SSH command naming that tenant as the username rather than switching.

#### Scenario: Choosing another tenant over SSH

- **WHEN** a member of HO and `test` connected as `ho@host` chooses `test` in the tenant view
- **THEN** the session stays in HO and names `ssh test@HOST`

### Requirement: An SSH session may run a tix command

When the first word of a session's command is the first word of a command the listener hosts, the
listener SHALL run that tix CLI command in-process, as the session's actor and in its tenant, against
the server's own service. It SHALL NOT start a shell or execute a program.

#### Scenario: Listing tasks over SSH

- **GIVEN** a key enrolled in tenant `acme`
- **WHEN** the client runs `ssh acme@host task ls -o json`
- **THEN** the session prints the tenant's tasks as JSON, as `tix task ls -o json` would, and exits 0

#### Scenario: Adding a task over SSH

- **WHEN** the client runs `ssh acme@host task add "x" -p INFRA`
- **THEN** the task is created in project INFRA by the key's actor

### Requirement: The hosted commands come from the capability registry

The commands an SSH session may run SHALL be exactly the CLI bindings of the capability registry
whose operation carries no SSH exemption, and the groups above them. Every other command SHALL be
refused with exit code 2 before anything runs.

#### Scenario: A command with no registry binding

- **WHEN** the client runs `ssh acme@host config ls` or `ssh acme@host serve`
- **THEN** the session exits 2 saying the command is not available over SSH

#### Scenario: An exempted command

- **WHEN** the client runs `ssh acme@host login`
- **THEN** the session exits 2 and nothing runs

### Requirement: Local target and credential flags are refused over SSH

A hosted command SHALL refuse `--db`, `--server`, `--token`, `--ctx`, `--config`, `--tenant`,
`--no-discovery`, `--allow-network-fs` and every `--log-*` flag with exit code 2, judged after the
command line is parsed.

#### Scenario: Pointing a command at another database

- **WHEN** the client runs `ssh acme@host task ls --db /var/lib/tix/other.db`
- **THEN** the session exits 2 naming the flag, and no database is opened

#### Scenario: Naming another tenant

- **WHEN** the client runs `ssh acme@host task ls --tenant other`
- **THEN** the session exits 2 and nothing of tenant `other` is read

### Requirement: A hosted command opens no file on the server

A hosted command SHALL refuse every flag or argument naming a file path other than `-`, with exit
code 2 and a message pointing at standard input or output, before it reads or writes anything.

#### Scenario: Writing an export to a server path

- **WHEN** the client runs `ssh acme@host export tasks -p INFRA --out /tmp/x.csv`
- **THEN** the session exits 2 and no file is created on the server

#### Scenario: Reading a mapping from a server path

- **WHEN** the client runs `ssh acme@host import tasks -p INFRA --mapping /etc/passwd`
- **THEN** the session exits 2 and the file is not read

### Requirement: Standard streams and the exit code pass through

A hosted command SHALL read the session's standard input, write its standard output and standard
error to the session's two streams, and end the session with the exit code the command line would
have returned.

#### Scenario: Export and import through redirection

- **WHEN** the client runs `ssh acme@host export tasks -p INFRA > infra.csv` and then
  `ssh acme@host import tasks -p OPS < infra.csv`
- **THEN** the file holds the CSV export and the tasks are imported into OPS

#### Scenario: A failing command

- **WHEN** the client runs `ssh acme@host task show NOPE-1`
- **THEN** the error is written to standard error and the session exits 3

### Requirement: Hosted commands are audited as SSH

Every call a hosted command makes SHALL carry the `ssh` access channel with the key fingerprint and
the client address, so an audit entry it writes records `via=ssh`.

#### Scenario: A task created over SSH

- **WHEN** the client runs `ssh acme@host task add "x"`
- **THEN** the audit entry for the creation records via `ssh` and the key's fingerprint

### Requirement: Hosted commands owe the second factor a board session owes

A command session SHALL owe a second factor exactly when a board session with the same key would,
and SHALL prove it before the command is read: at the board's prompt with a terminal, or once from a
`TIX_CODE` environment variable without one. Calls over SSH SHALL be judged on the `ssh` surface.

#### Scenario: A command without a terminal and without a code

- **GIVEN** a tenant requiring a second factor for SSH and an enrolled person
- **WHEN** the client runs `ssh acme@host task ls` with no terminal and no `TIX_CODE`
- **THEN** the session is refused naming `ssh -t` and `TIX_CODE`, and nothing is read

#### Scenario: A command with a valid code

- **WHEN** the same client sends a current code as `TIX_CODE`
- **THEN** the command runs

### Requirement: Hosted commands are bounded

A hosted command SHALL hold a session slot, register as a live connection, refuse more than 128
words or a word carrying a control character, read at most `server.max_import_bytes` of standard
input and be cancelled after the listener's command timeout.

#### Scenario: An oversized command line

- **WHEN** the command carries a word with an escape character
- **THEN** the session exits 2 before anything runs

#### Scenario: Input past the limit

- **WHEN** standard input carries more than `server.max_import_bytes`
- **THEN** the command fails naming the limit and nothing is imported

### Requirement: A demo listener hosts no commands

A listener in demo mode SHALL refuse every hosted command, because a sandbox key is a stranger.

#### Scenario: A sandbox visitor runs a command

- **WHEN** a client of a demo listener runs `ssh host task ls`
- **THEN** the session is refused and nothing runs

### Requirement: A hosted command whose client stops reading is stopped

A hosted command SHALL be stopped and its session closed when a write of its output has waited on the
client for longer than the listener's write stall timeout, two minutes by default.

#### Scenario: A client that stopped reading an export

- **WHEN** a client runs `ssh acme@host export` and reads nothing
- **THEN** the session is closed after the write stall timeout and its slot is given back

### Requirement: A running hosted command is stopped when its key loses standing

The listener SHALL resolve a running command's key again at its recheck interval, 30 seconds by
default, and SHALL stop the command with exit code 5 when the key no longer resolves to the same
actor, tenant and role.

#### Scenario: A key revoked mid-command

- **GIVEN** a hosted command waiting on standard input
- **WHEN** the key is revoked
- **THEN** the command stops with exit code 5 within one recheck interval

### Requirement: Hosted standard input and output are byte-exact

A hosted command's standard input and output SHALL carry the session's bytes unchanged with or
without a pseudo-terminal, and a prompt SHALL still see a terminal when one was requested.

#### Scenario: An export under ssh -t

- **WHEN** a client runs `ssh -t acme@host export tasks -p INFRA`
- **THEN** the output is byte for byte the output without `-t`

### Requirement: Each channel keeps its own state

The listener SHALL keep what one session channel owns, its actor, registration and watchdogs, out of
the connection's shared context, and SHALL end a channel's watchdogs when the channel ends.

#### Scenario: Two channels on one connection

- **WHEN** one connection runs a long command and a short one at once
- **THEN** the short one's end leaves the long one registered, and the long one's end leaves none

### Requirement: A disabled actor or account opens no SSH session

The listener SHALL refuse an enrolled key whose actor is disabled in its tenant, or whose account
is disabled, whichever tenant the disable was made in, and SHALL refuse a key whose actor holds no
membership in the tenant.

#### Scenario: SCIM deactivation keeps the key and ends its access

- **GIVEN** an enrolled key whose actor SCIM deactivated
- **WHEN** the key connects
- **THEN** the session is refused

#### Scenario: An account disabled in another tenant

- **GIVEN** one account with a key enrolled in two tenants
- **WHEN** the account is disabled from the first tenant
- **THEN** the key is refused in both

#### Scenario: A removed member's key

- **GIVEN** a key whose actor's membership was removed
- **WHEN** the key connects
- **THEN** the session is refused, `whoami` included

### Requirement: An open SSH session is closed when its key loses standing

The listener SHALL resolve the key of an open terminal interface or watch again every recheck
interval, 30 seconds by default, and SHALL close the session when the key no longer resolves to the
same actor, tenant and role.

#### Scenario: A board left open by a deactivated person

- **GIVEN** an open terminal interface
- **WHEN** its actor is disabled
- **THEN** the session is closed within one recheck interval

### Requirement: Removing a member revokes their SSH keys

Removing an actor's membership of a tenant SHALL revoke the SSH keys the actor holds in that tenant
in the same transaction.

#### Scenario: A key does not outlive the membership

- **WHEN** an administrator removes a member who has an enrolled key
- **THEN** the key is listed as revoked

### Requirement: Unauthenticated SSH connections are bounded

The listener SHALL close a connection that has not authenticated within its handshake deadline, 20
seconds by default, and SHALL refuse a new connection before greeting it while 10 connections from
the same source address, or 100 in all, have not authenticated. A connection SHALL stop counting
once it authenticates.

#### Scenario: A connection that never authenticates

- **WHEN** a client connects and sends nothing
- **THEN** the listener closes the connection at the handshake deadline

#### Scenario: Too many waiting connections from one address

- **GIVEN** a source address holding as many unauthenticated connections as its cap
- **WHEN** it opens another
- **THEN** the listener closes it without a greeting

#### Scenario: Signed-in sessions do not count

- **WHEN** one address holds more authenticated connections than the cap
- **THEN** each was admitted
