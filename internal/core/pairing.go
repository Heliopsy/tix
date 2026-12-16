// SPDX-License-Identifier: AGPL-3.0-or-later

package core

import (
	"net/url"
	"strings"
	"time"
)

// PairingTTL is how long a pairing code works. It is short because the code
// is drawn on a screen, where it can be photographed or kept in scrollback.
const PairingTTL = 10 * time.Minute

// LoginMethodPair is the sign-in method of a session a pairing minted.
const LoginMethodPair = "pair"

// The link a pairing is drawn as: tix://pair?v=1&server=URL&tenant=KEY&code=CODE.
const (
	PairingScheme      = "tix"
	PairingHost        = "pair"
	PairingLinkVersion = "1"
)

// PairingKind says what redeeming a pairing gives the app.
type PairingKind string

// Pairing kinds.
const (
	// PairingSession signs the pairing's person in, as a sign-in would.
	PairingSession PairingKind = "session"
	// PairingToken mints an API token for the pairing's actor.
	PairingToken PairingKind = "token"
)

// CreatePairingInput asks for a one-time code the tix mobile app scans. With
// no scopes it signs in the caller's own person; with scopes it mints a token
// for an actor, as CreateTokenInput would.
type CreatePairingInput struct {
	// ActorID is the actor the app acts as, by identifier or handle; empty
	// means the caller. Only a token pairing may name another actor.
	ActorID string `json:"actor_id,omitempty" yaml:"actor_id,omitempty"`
	// Name labels the token a token pairing mints; empty picks one from the
	// time of pairing.
	Name string `json:"name,omitempty" yaml:"name,omitempty"`
	// Scopes make it a token pairing: the token carries them, each one the
	// caller must hold. Empty makes it a sign-in pairing.
	Scopes []Scope `json:"scopes,omitempty" yaml:"scopes,omitempty"`
	// ProjectID confines the token to one project, by key or identifier.
	ProjectID string `json:"project_id,omitempty" yaml:"project_id,omitempty"`
	// ExpiresAt is when the token stops working, RFC 3339; omitted means it
	// does not expire.
	ExpiresAt *time.Time `json:"expires_at,omitempty" yaml:"expires_at,omitempty"`
	// RequireClaim mints a token that changes a task only while its actor
	// holds a live claim on it.
	RequireClaim bool `json:"require_claim,omitempty" yaml:"require_claim,omitempty"`
}

// Kind is the pairing the input asks for.
func (in CreatePairingInput) Kind() PairingKind {
	if len(in.Scopes) == 0 {
		return PairingSession
	}
	return PairingToken
}

// Token is the token a token pairing mints, named name when the input names none.
func (in CreatePairingInput) Token(name string) CreateTokenInput {
	if strings.TrimSpace(in.Name) != "" {
		name = in.Name
	}
	return CreateTokenInput{Name: name, ActorID: in.ActorID, Scopes: in.Scopes, ProjectID: in.ProjectID,
		ExpiresAt: in.ExpiresAt, RequireClaim: in.RequireClaim}
}

// Validate checks the input.
func (in CreatePairingInput) Validate() error {
	if in.Kind() == PairingToken {
		return in.Token("pairing").Validate()
	}
	field := ""
	switch {
	case strings.TrimSpace(in.Name) != "":
		field = "name"
	case strings.TrimSpace(in.ProjectID) != "":
		field = "project_id"
	case in.ExpiresAt != nil:
		field = "expires_at"
	case in.RequireClaim:
		field = "require_claim"
	}
	if field != "" {
		return Invalid("%s belongs to a token pairing; give scopes to pair a token, or leave it out to sign "+
			"yourself in", field).WithDetail(DetailField, field)
	}
	return nil
}

// Pairing is a pending one-time code, without the code.
type Pairing struct {
	// ID identifies the pairing in the audit trail.
	ID string `json:"id" yaml:"id"`
	// TenantID is the tenant the app joins.
	TenantID string `json:"tenant_id" yaml:"tenant_id"`
	// TenantKey is that tenant's key, which the app sends as X-Tix-Tenant.
	TenantKey string `json:"tenant_key" yaml:"tenant_key"`
	// Kind is session for a sign-in pairing and token for a token pairing.
	Kind PairingKind `json:"kind" yaml:"kind"`
	// ActorID is the actor the app acts as.
	ActorID string `json:"actor_id" yaml:"actor_id"`
	// ActorHandle is that actor's handle.
	ActorHandle string `json:"actor_handle,omitempty" yaml:"actor_handle,omitempty"`
	// CreatedBy is the actor who created the pairing.
	CreatedBy string `json:"created_by" yaml:"created_by"`
	// TokenName is the name of the token a token pairing mints.
	TokenName string `json:"token_name,omitempty" yaml:"token_name,omitempty"`
	// Scopes are the scopes that token carries.
	Scopes []Scope `json:"scopes,omitempty" yaml:"scopes,omitempty"`
	// ProjectID is the project that token is confined to.
	ProjectID string `json:"project_id,omitempty" yaml:"project_id,omitempty"`
	// TokenExpiresAt is when that token stops working, RFC 3339; absent when
	// it does not expire.
	TokenExpiresAt *time.Time `json:"token_expires_at,omitempty" yaml:"token_expires_at,omitempty"`
	// RequireClaim reports that token changes a task only under its actor's
	// live claim.
	RequireClaim bool `json:"require_claim,omitempty" yaml:"require_claim,omitempty"`
	// CreatedAt is when the pairing was created, RFC 3339.
	CreatedAt time.Time `json:"created_at" yaml:"created_at"`
	// ExpiresAt is when the code stops working, RFC 3339.
	ExpiresAt time.Time `json:"expires_at" yaml:"expires_at"`
}

// IssuedPairing is a pairing with its code, returned once by the call that
// created it.
type IssuedPairing struct {
	Pairing
	// Code is the one-time secret the app redeems.
	Code string `json:"code" yaml:"code"`
	// Server is the server root the app reaches, empty when no address is
	// known.
	Server string `json:"server,omitempty" yaml:"server,omitempty"`
	// Link is the tix://pair link the QR code holds, empty without Server.
	Link string `json:"link,omitempty" yaml:"link,omitempty"`
}

// At sets the server address the link is built on, and the link.
func (p *IssuedPairing) At(server string) {
	p.Server = strings.TrimRight(strings.TrimSpace(server), "/")
	p.Link = PairingLink(p.Server, p.TenantKey, p.Code)
}

// RedeemPairingInput is the code the app scanned.
type RedeemPairingInput struct {
	// Code is the one-time code from the link. Required.
	Code string `json:"code" yaml:"code"`
}

// PairingResult is what a redeemed pairing gives the app: a token for a
// token pairing, and for a sign-in pairing a session or the second factor
// challenge a sign-in would answer, completed at the sign-in route.
type PairingResult struct {
	// Kind is session or token.
	Kind PairingKind `json:"kind" yaml:"kind"`
	// TenantID is the tenant the credential works in.
	TenantID string `json:"tenant_id" yaml:"tenant_id"`
	// TenantKey is that tenant's key, sent as X-Tix-Tenant from now on.
	TenantKey string `json:"tenant_key" yaml:"tenant_key"`
	// ActorID is the actor the credential acts as.
	ActorID string `json:"actor_id" yaml:"actor_id"`
	// ActorHandle is that actor's handle.
	ActorHandle string `json:"actor_handle,omitempty" yaml:"actor_handle,omitempty"`
	// Token is the token a token pairing minted, its value shown once.
	Token *IssuedToken `json:"token,omitempty" yaml:"token,omitempty"`
	LoginResult
}

// PairingLink is the tix://pair link for a code, or "" without a server.
func PairingLink(server, tenant, code string) string {
	if server == "" || code == "" {
		return ""
	}
	q := url.Values{}
	q.Set("v", PairingLinkVersion)
	q.Set("server", server)
	q.Set("tenant", tenant)
	q.Set("code", code)
	return (&url.URL{Scheme: PairingScheme, Host: PairingHost, RawQuery: q.Encode()}).String()
}

// PairingLinkParts is a tix://pair link read back.
type PairingLinkParts struct {
	// Server is the server root the app reaches.
	Server string
	// Tenant is the tenant key, sent as X-Tix-Tenant.
	Tenant string
	// Code is the one-time code to redeem.
	Code string
}

// ParsePairingLink reads a tix://pair link. A link of another version is
// refused rather than guessed at.
func ParsePairingLink(link string) (PairingLinkParts, error) {
	u, err := url.Parse(strings.TrimSpace(link))
	if err != nil || !strings.EqualFold(u.Scheme, PairingScheme) || !strings.EqualFold(u.Host, PairingHost) {
		return PairingLinkParts{}, Invalid("not a tix://pair link")
	}
	q := u.Query()
	if v := q.Get("v"); v != PairingLinkVersion {
		return PairingLinkParts{}, Invalid("pairing link version %q is not one this tix reads", v)
	}
	out := PairingLinkParts{Server: q.Get("server"), Tenant: q.Get("tenant"), Code: q.Get("code")}
	server, err := url.Parse(out.Server)
	if out.Code == "" || err != nil || (server.Scheme != "https" && server.Scheme != "http") || server.Host == "" {
		return PairingLinkParts{}, Invalid("pairing link lacks a server address or a code")
	}
	return out, nil
}
