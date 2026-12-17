// SPDX-License-Identifier: AGPL-3.0-or-later

package sqlite

import (
	"context"
	"database/sql"
	"time"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/id"
	"github.com/heliopsy/tix/internal/store"
	sqlb "github.com/heliopsy/tix/internal/store/sql"
)

var pairingColumns = []string{
	"id", "code_hash", "kind", "actor_id", "user_id", "created_by", "method", "token_name", "scopes",
	"project_id", "token_expires_at", "require_claim", "issued_by", "created_at", "expires_at",
}

// CreatePairing records a pairing, after pruning the tenant's expired ones.
func (t *tx) CreatePairing(ctx context.Context, p *store.Pairing, now time.Time) error {
	if err := t.prunePairings(ctx, now); err != nil {
		return err
	}
	if p.ID == "" {
		p.ID = id.New()
	}
	p.TenantID = t.scope.TenantID
	scopes, err := sqlb.JSONText(p.Scopes, "[]")
	if err != nil {
		return core.Internal("encoding scopes of pairing %q", p.ID).Wrap(err)
	}
	ins := t.insert("pairings").
		Set("id", p.ID).
		Set("code_hash", p.CodeHash).
		Set("kind", string(p.Kind)).
		Set("actor_id", p.ActorID).
		Set("user_id", sqlb.NullText(p.UserID)).
		Set("created_by", p.CreatedBy).
		Set("method", p.Method).
		Set("token_name", p.TokenName).
		Set("scopes", scopes).
		Set("project_id", sqlb.NullText(p.ProjectID)).
		Set("token_expires_at", sqlb.NullTimeText(p.TokenExpiresAt)).
		Set("require_claim", sqlb.BoolInt(p.RequireClaim)).
		Set("issued_by", sqlb.NullText(p.IssuedBy)).
		Set("created_at", sqlb.TimeText(p.CreatedAt)).
		Set("expires_at", sqlb.TimeText(p.ExpiresAt))
	_, err = t.execInsert(ctx, ins, "recording a pairing")
	return err
}

// GetPairing returns an unexpired pairing by its code's hash.
func (t *tx) GetPairing(ctx context.Context, codeHash string, now time.Time) (*store.Pairing, error) {
	q, args := t.builder("pairings").Select(pairingColumns...).Where("code_hash = ?", codeHash).Limit(1).
		SelectQuery()
	p, err := t.scanPairing(t.ex.QueryRowContext(ctx, q, args...))
	if err != nil {
		if core.IsKind(err, core.KindNotFound) {
			return nil, core.NotFound("pairing")
		}
		return nil, err
	}
	if !p.ExpiresAt.After(now) {
		return nil, core.NotFound("pairing")
	}
	return p, nil
}

// TakePairing deletes and returns an unexpired pairing by its code's hash,
// after pruning the tenant's expired ones. The delete decides: a take that
// deletes no row lost to another.
func (t *tx) TakePairing(ctx context.Context, codeHash string, now time.Time) (*store.Pairing, error) {
	if err := t.prunePairings(ctx, now); err != nil {
		return nil, err
	}
	p, err := t.GetPairing(ctx, codeHash, now)
	if err != nil {
		return nil, err
	}
	n, err := t.execDelete(ctx, t.builder("pairings").Where("id = ?", p.ID), "taking a pairing")
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, core.NotFound("pairing")
	}
	return p, nil
}

// prunePairings deletes the tenant's pairings that expired before now.
func (t *tx) prunePairings(ctx context.Context, now time.Time) error {
	_, err := t.execDelete(ctx, t.builder("pairings").Where("expires_at <= ?", sqlb.TimeText(now)),
		"pruning expired pairings")
	return err
}

func (t *tx) scanPairing(row scanner) (*store.Pairing, error) {
	var (
		p                     store.Pairing
		kind, scopes          string
		user, project, issuer sql.NullString
		tokenExpires          sql.NullString
		created, expires      sql.NullString
		claim                 int64
	)
	if err := row.Scan(&p.ID, &p.CodeHash, &kind, &p.ActorID, &user, &p.CreatedBy, &p.Method, &p.TokenName,
		&scopes, &project, &tokenExpires, &claim, &issuer, &created, &expires); err != nil {
		return nil, mapErr(err, "reading pairing")
	}
	p.TenantID = t.scope.TenantID
	p.Kind = core.PairingKind(kind)
	p.UserID, p.ProjectID, p.IssuedBy = sqlb.Text(user), sqlb.Text(project), sqlb.Text(issuer)
	p.RequireClaim = sqlb.Bool(claim)
	if err := sqlb.ParseJSON(scopes, &p.Scopes); err != nil {
		return nil, core.Internal("decoding scopes of pairing %q", p.ID).Wrap(err)
	}
	var err error
	if p.TokenExpiresAt, err = sqlb.ScanNullTime(tokenExpires); err != nil {
		return nil, err
	}
	if p.CreatedAt, err = sqlb.ScanTime(created); err != nil {
		return nil, err
	}
	if p.ExpiresAt, err = sqlb.ScanTime(expires); err != nil {
		return nil, err
	}
	return &p, nil
}
