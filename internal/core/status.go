// SPDX-License-Identifier: AGPL-3.0-or-later

package core

import (
	"context"
	"time"
)

// StatusService reports what the installation holds and what is running in it.
type StatusService interface {
	// Status reports the health of the installation and the caller's tenant.
	// It covers the version and schema, the registered server processes and
	// whether each still heartbeats, the tenant's work counts, and the state of
	// second-factor sign-in. It only reads.
	Status(ctx context.Context) (*StatusReport, error)
}

// Server liveness constants.
const (
	// ServerHeartbeatInterval is how often a running server refreshes its row.
	ServerHeartbeatInterval = 30 * time.Second

	// ServerStaleBeats is how many missed heartbeats make a server gone. One
	// missed beat is a busy machine or a slow write, three is a process that
	// has stopped.
	//
	// The judgement is the reader's and needs no sweeper to have run, exactly
	// as a lease expiry is authoritative the moment it passes. That matters
	// because the case this table exists for is the one where nothing tidied
	// up: a graceful shutdown deletes its own row, so every row a reader has to
	// judge belongs to a process that crashed, was killed, or is unreachable.
	ServerStaleBeats = 3

	// ServerStaleAfter is how long a server beating at the default interval may
	// go unseen before a reader calls it gone. A server that beats at some
	// other cadence is judged against its own: see Server.StaleAfter.
	ServerStaleAfter = ServerStaleBeats * ServerHeartbeatInterval

	// ServerForgetAfter is how long an unseen row is kept before a registering
	// server deletes it. This is hygiene, not correctness: a row that outlives
	// it still reads as stale, and a purge that never runs changes nothing a
	// reader sees.
	ServerForgetAfter = 7 * 24 * time.Hour
)

// ServerSurface names a surface a server process serves.
type ServerSurface string

// The surfaces a server can serve.
const (
	ServerSurfaceAPI ServerSurface = "api"
	ServerSurfaceWS  ServerSurface = "ws"
	ServerSurfaceWeb ServerSurface = "web"
	ServerSurfaceSSH ServerSurface = "ssh"
)

// ServerSurfaces lists every surface a server can serve, in the order a reader
// should see them.
var ServerSurfaces = []ServerSurface{
	ServerSurfaceAPI, ServerSurfaceWS, ServerSurfaceWeb, ServerSurfaceSSH,
}

// Valid reports whether s is a surface this build serves.
func (s ServerSurface) Valid() bool {
	for _, known := range ServerSurfaces {
		if s == known {
			return true
		}
	}
	return false
}

// Server is one server process registered against this installation.
//
// Every field here is installation state. Nothing on it names a tenant, a
// tenant key, a hostname that resolves to one, or an actor, which is what
// allows the row to be shown at all: a server serves every tenant, so a row
// that disclosed one would disclose it to all the others.
//
// Connections are deliberately absent. A connection is held in one process's
// memory and a stored count would be true only inside that process and only
// until the next socket closed, so the count reaches a reader from the process
// that has it or not at all.
type Server struct {
	ID       string          `json:"id" yaml:"id"`
	Address  string          `json:"address" yaml:"address"`
	Version  string          `json:"version" yaml:"version"`
	Surfaces []ServerSurface `json:"surfaces" yaml:"surfaces"`
	// StartedAt is when the process registered, which is its uptime.
	StartedAt time.Time `json:"started_at" yaml:"started_at"`
	// LastSeenAt is the last heartbeat. Attached is derived from it.
	LastSeenAt time.Time `json:"last_seen_at" yaml:"last_seen_at"`
	// HeartbeatInterval is the cadence this process promised to beat at, which
	// is what its own staleness threshold is three of. A zero is a row written
	// before the cadence was recorded and reads as the default.
	HeartbeatInterval Duration `json:"heartbeat_interval" yaml:"heartbeat_interval"`
}

// StaleAfter is how long this server may go unseen before a reader calls it
// gone: three of the beats the row itself declares.
//
// It is derived per server rather than fixed, because the writer is the only
// party that knows its own cadence. A threshold taken from the default instead
// is wrong in both directions for anybody who set --heartbeat-interval: too
// short for a slow beater, which reads a live server as down, and too long for
// a fast one, which reads a dead server as up.
func (s Server) StaleAfter() time.Duration {
	interval := time.Duration(s.HeartbeatInterval)
	if interval <= 0 {
		interval = ServerHeartbeatInterval
	}
	return ServerStaleBeats * interval
}

// Attached reports whether the server was heartbeating as of now.
//
// It takes the instant rather than reading a clock, both because this package
// is stdlib only and because a judgement a caller can pin is a judgement a test
// can make without waiting.
func (s Server) Attached(now time.Time) bool {
	return now.Sub(s.LastSeenAt) <= s.StaleAfter()
}

// UptimeAt reports how long the server was up as of now.
//
// For a server that stopped heartbeating it measures to the last beat, not to
// now. A process that died ten minutes ago has not been running for ten more
// minutes, and a figure called uptime that keeps climbing for a dead server is
// the kind of number somebody puts on a dashboard and then believes. It is
// whole seconds: the status page printed "up 2h4m25.838841107s".
func (s Server) UptimeAt(now time.Time) Duration {
	until := now
	if !s.Attached(now) {
		until = s.LastSeenAt
	}
	if s.StartedAt.IsZero() || until.Before(s.StartedAt) {
		return 0
	}
	return Duration(until.Sub(s.StartedAt).Truncate(time.Second))
}

// StatusAt renders the row as a reader receives it, judged against one instant.
func (s Server) StatusAt(now time.Time) ServerStatus {
	return ServerStatus{
		ID:                s.ID,
		Address:           s.Address,
		Version:           s.Version,
		Surfaces:          s.Surfaces,
		StartedAt:         s.StartedAt,
		LastSeenAt:        s.LastSeenAt,
		HeartbeatInterval: Duration(s.StaleAfter() / ServerStaleBeats),
		Uptime:            s.UptimeAt(now),
		Attached:          s.Attached(now),
	}
}

// ServerStatus is one server as a reader receives it: the stored row spelled
// out, plus the two things only a reader can supply.
//
// The row's fields are repeated rather than embedded because an embedded
// struct inlines by default in one encoder and nests in the other, and the JSON
// shape here is a contract that should not depend on which of the two somebody
// reads it through.
type ServerStatus struct {
	// ID identifies the server process.
	ID string `json:"id" yaml:"id"`
	// Address is the address the process listens on.
	Address string `json:"address" yaml:"address"`
	// Version is the tix version the process runs.
	Version string `json:"version" yaml:"version"`
	// Surfaces are what the process serves.
	Surfaces []ServerSurface `json:"surfaces" yaml:"surfaces"`
	// StartedAt is when the process registered, RFC 3339.
	StartedAt time.Time `json:"started_at" yaml:"started_at"`
	// LastSeenAt is the process's last heartbeat, RFC 3339.
	LastSeenAt time.Time `json:"last_seen_at" yaml:"last_seen_at"`

	// HeartbeatInterval is the cadence this server beats at, resolved to the
	// default for a row that predates the column. Attached is judged against
	// three of it, so a consumer that wants a finer judgement than the boolean
	// has the threshold rather than having to assume one.
	HeartbeatInterval Duration `json:"heartbeat_interval" yaml:"heartbeat_interval"`

	// Uptime is how long the process had been running when the report was
	// taken, so a reader need not subtract two instants to learn it.
	Uptime Duration `json:"uptime" yaml:"uptime"`

	// Attached is the reader's own staleness judgement, carried in the
	// document so that no consumer has to know the threshold. Two consumers
	// deriving it separately is how two dashboards come to disagree.
	Attached bool `json:"attached" yaml:"attached"`

	// Connections is how many connections this server is holding, and is set
	// only for the server that produced the report. A nil is "not known",
	// which is not the same claim as zero, so it is omitted rather than
	// rendered.
	Connections *int `json:"connections,omitempty" yaml:"connections,omitempty"`
}

// Installation describes the store the report was taken against.
type Installation struct {
	// Version is the tix version that produced the report.
	Version string `json:"version" yaml:"version"`
	// SchemaVersion is the highest database migration applied.
	SchemaVersion int `json:"schema_version" yaml:"schema_version"`
	// Store is the resolved target, with any password already redacted.
	Store string `json:"store,omitempty" yaml:"store,omitempty"`
	// Engine is the database engine, "sqlite" or "postgres".
	Engine string `json:"engine,omitempty" yaml:"engine,omitempty"`
	// ObservedAt is the instant every staleness judgement in this report was
	// made against.
	ObservedAt time.Time `json:"observed_at" yaml:"observed_at"`
}

// Work counts what the caller's own tenant holds, plus the number of tenants
// the caller can see.
//
// Tenants is deliberately what this reader could already list rather than what
// the installation holds. An installation-wide count would tell the
// administrator of one tenant that six others exist, which nothing else in the
// product tells them.
type Work struct {
	// Tenants is how many tenants the caller can see.
	Tenants int `json:"tenants" yaml:"tenants"`
	// Projects is how many projects the tenant holds.
	Projects int `json:"projects" yaml:"projects"`
	// Tasks is how many tasks the tenant holds, trashed ones excluded.
	Tasks int `json:"tasks" yaml:"tasks"`
	// Claimed is how many tasks hold an unexpired lease.
	Claimed int `json:"claimed" yaml:"claimed"`
	// LeasesExpiredUnswept are claims past their expiry that the sweeper has
	// not yet cleared. They read as unclaimed already; the figure says how much
	// the sweeper is behind.
	LeasesExpiredUnswept int `json:"leases_expired_unswept" yaml:"leases_expired_unswept"`
	// WebhooksPending is how many webhook deliveries await a first or next attempt.
	WebhooksPending int `json:"webhooks_pending" yaml:"webhooks_pending"`
	// WebhooksFailed is how many webhook deliveries have failed for good.
	WebhooksFailed int `json:"webhooks_failed" yaml:"webhooks_failed"`
	// NumberingBehind lists the projects whose task number counter reads below
	// the highest number one of their tasks holds, trashed ones included.
	// Empty on a sound store.
	NumberingBehind []NumberingLag `json:"numbering_behind,omitempty" yaml:"numbering_behind,omitempty"`
}

// NumberingLag is one project whose task number counter is behind its tasks.
type NumberingLag struct {
	// Project is the project's key.
	Project string `json:"project" yaml:"project"`
	// Counter is the last number the project's counter issued.
	Counter int64 `json:"counter" yaml:"counter"`
	// Highest is the highest number a task of the project holds.
	Highest int64 `json:"highest" yaml:"highest"`
}

// StatusReport is the whole answer to "what exists and what is running".
type StatusReport struct {
	// Installation describes the store and the build that read it.
	Installation Installation `json:"installation" yaml:"installation"`
	// Servers is never nil, so a consumer iterating it need not nil-check.
	Servers []ServerStatus `json:"servers" yaml:"servers"`
	// Work counts what the caller's tenant holds.
	Work Work `json:"work" yaml:"work"`
	// SecondFactor reports the state of TOTP for this installation and this
	// tenant. It rides the status report rather than a diagnostic method of
	// its own so that every surface that already shows status shows it, and
	// so that nothing new has to be bound on three surfaces to report a fact.
	SecondFactor TOTPReport `json:"second_factor" yaml:"second_factor"`
	// AnsweringServer identifies the server that produced this report. It is
	// known whether or not that server has registered itself, which Servers
	// is not: a server started with --no-registry serves this request and
	// appears in no row, so a report without this field says nothing is
	// attached while something is demonstrably answering. Empty when the
	// report was produced against a database directly, with no server in the
	// picture at all, which is the one case where "nothing is serving this
	// store" is true.
	AnsweringServer string `json:"answering_server,omitempty" yaml:"answering_server,omitempty"`
}

// AnsweringRegistered reports whether the server that answered is one of the
// servers listed. False with a non-empty AnsweringServer means the answering
// server is not counting itself, which is what --no-registry asks for.
func (r StatusReport) AnsweringRegistered() bool {
	if r.AnsweringServer == "" {
		return false
	}
	for _, s := range r.Servers {
		if s.ID == r.AnsweringServer {
			return true
		}
	}
	return false
}

// AttachedCount reports how many of the listed servers are heartbeating.
func (r StatusReport) AttachedCount() int {
	n := 0
	for _, s := range r.Servers {
		if s.Attached {
			n++
		}
	}
	return n
}
