// SPDX-License-Identifier: AGPL-3.0-or-later

package sqlite

import (
	"context"
	"database/sql"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/id"
	"github.com/heliopsy/tix/internal/store"
	sqlb "github.com/heliopsy/tix/internal/store/sql"
)

var instanceSSOColumns = []string{
	"id", "key", "kind", "display_name", "enabled", "allowed_domains", "config",
	"secret_sealed", "secret_nonce", "secret_hint", "created_at", "updated_at",
}

func scanInstanceSSO(s scanner) (core.InstanceSSOProvider, error) {
	var (
		i                core.InstanceSSOProvider
		enabled          int64
		domains, config  string
		created, updated sql.NullString
		cfg              ssoConfig
	)
	if err := s.Scan(&i.ID, &i.Key, &i.Kind, &i.DisplayName, &enabled, &domains, &config,
		&i.SealedSecret, &i.SecretNonce, &i.SecretHint, &created, &updated); err != nil {
		return core.InstanceSSOProvider{}, mapErr(err, "scanning instance sso provider")
	}
	i.Enabled = sqlb.Bool(enabled)
	if err := decodeInstanceSSO(&i, domains, config, &cfg); err != nil {
		return core.InstanceSSOProvider{}, err
	}
	var err error
	if i.CreatedAt, err = sqlb.ScanTime(created); err != nil {
		return core.InstanceSSOProvider{}, err
	}
	if i.UpdatedAt, err = sqlb.ScanTime(updated); err != nil {
		return core.InstanceSSOProvider{}, err
	}
	return i, nil
}

func decodeInstanceSSO(i *core.InstanceSSOProvider, domains, config string, cfg *ssoConfig) error {
	if err := sqlb.ParseJSON(domains, &i.AllowedDomains); err != nil {
		return core.Internal("decoding allowed domains of instance sso provider %q", i.Key).Wrap(err)
	}
	if err := sqlb.ParseJSON(config, cfg); err != nil {
		return core.Internal("decoding settings of instance sso provider %q", i.Key).Wrap(err)
	}
	i.Issuer, i.ClientID, i.Scopes = cfg.Issuer, cfg.ClientID, cfg.Scopes
	i.EmailClaim, i.NameClaim, i.UsernameClaim, i.GroupsClaim = cfg.EmailClaim, cfg.NameClaim, cfg.UsernameClaim, cfg.GroupsClaim
	i.MFAValues, i.AllowedOrgs, i.WebURL, i.APIURL = cfg.MFAValues, cfg.AllowedOrgs, cfg.WebURL, cfg.APIURL
	if len(i.AllowedDomains) == 0 {
		i.AllowedDomains = nil
	}
	i.SecretSet = i.SealedSecret != ""
	return nil
}

func encodeInstanceSSO(i *core.InstanceSSOProvider) (domains, config string, err error) {
	if domains, err = sqlb.JSONText(i.AllowedDomains, "[]"); err != nil {
		return "", "", core.Internal("encoding allowed domains of instance sso provider %q", i.Key).Wrap(err)
	}
	cfg := ssoConfig{Issuer: i.Issuer, ClientID: i.ClientID, Scopes: i.Scopes, EmailClaim: i.EmailClaim,
		NameClaim: i.NameClaim, UsernameClaim: i.UsernameClaim, GroupsClaim: i.GroupsClaim, MFAValues: i.MFAValues,
		AllowedOrgs: i.AllowedOrgs, WebURL: i.WebURL, APIURL: i.APIURL}
	if config, err = sqlb.JSONText(cfg, "{}"); err != nil {
		return "", "", core.Internal("encoding settings of instance sso provider %q", i.Key).Wrap(err)
	}
	return domains, config, nil
}

// ListInstanceSSOProviders returns the installation's instance providers, by key.
func (t *tx) ListInstanceSSOProviders(ctx context.Context) ([]core.InstanceSSOProvider, error) {
	b := t.builder("instance_sso_providers").Select(instanceSSOColumns...).OrderBy("key", core.Ascending)
	rows, err := t.query(ctx, b, "listing instance sso providers")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := []core.InstanceSSOProvider{}
	for rows.Next() {
		i, err := scanInstanceSSO(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, i)
	}
	return out, mapRowsErr(rows, "listing instance sso providers")
}

// GetInstanceSSOProvider returns an instance provider by identifier or key.
func (t *tx) GetInstanceSSOProvider(ctx context.Context, ref string) (*core.InstanceSSOProvider, error) {
	for _, col := range []string{"id", "key"} {
		b := t.builder("instance_sso_providers").Select(instanceSSOColumns...).Where(col+" = ?", ref).Limit(1)
		q, args := b.SelectQuery()
		i, err := scanInstanceSSO(t.ex.QueryRowContext(ctx, q, args...))
		if err == nil {
			return &i, nil
		}
		if !core.IsKind(err, core.KindNotFound) {
			return nil, err
		}
	}
	return nil, core.NotFound("instance sso provider %q", ref)
}

// CreateInstanceSSOProvider inserts an instance provider.
func (t *tx) CreateInstanceSSOProvider(ctx context.Context, i *core.InstanceSSOProvider) error {
	if i.ID == "" {
		i.ID = id.New()
	}
	now := t.store.clock.Now()
	i.CreatedAt, i.UpdatedAt = now, now
	domains, config, err := encodeInstanceSSO(i)
	if err != nil {
		return err
	}
	ins := t.insert("instance_sso_providers").
		Set("id", i.ID).
		Set("key", i.Key).
		Set("kind", string(i.Kind)).
		Set("display_name", i.DisplayName).
		Set("enabled", sqlb.BoolInt(i.Enabled)).
		Set("allowed_domains", domains).
		Set("config", config).
		Set("secret_sealed", i.SealedSecret).
		Set("secret_nonce", i.SecretNonce).
		Set("secret_hint", i.SecretHint).
		Set("created_at", sqlb.TimeText(i.CreatedAt)).
		Set("updated_at", sqlb.TimeText(i.UpdatedAt))
	_, err = t.execInsert(ctx, ins, "creating instance sso provider %q", i.Key)
	return err
}

// UpdateInstanceSSOProvider rewrites an instance provider; its key and kind stay.
func (t *tx) UpdateInstanceSSOProvider(ctx context.Context, i *core.InstanceSSOProvider) error {
	i.UpdatedAt = t.store.clock.Now()
	domains, config, err := encodeInstanceSSO(i)
	if err != nil {
		return err
	}
	upd := t.builder("instance_sso_providers").Where("id = ?", i.ID).
		Set("display_name", i.DisplayName).
		Set("enabled", sqlb.BoolInt(i.Enabled)).
		Set("allowed_domains", domains).
		Set("config", config).
		Set("secret_sealed", i.SealedSecret).
		Set("secret_nonce", i.SecretNonce).
		Set("secret_hint", i.SecretHint).
		Set("updated_at", sqlb.TimeText(i.UpdatedAt))
	n, err := t.execUpdate(ctx, upd, "updating instance sso provider %q", i.Key)
	if err == nil && n == 0 {
		return core.NotFound("instance sso provider %q", i.Key)
	}
	return err
}

// DeleteInstanceSSOProvider removes an instance provider.
func (t *tx) DeleteInstanceSSOProvider(ctx context.Context, providerID string) error {
	n, err := t.execDelete(ctx, t.builder("instance_sso_providers").Where("id = ?", providerID),
		"deleting instance sso provider %q", providerID)
	if err == nil && n == 0 {
		return core.NotFound("instance sso provider %q", providerID)
	}
	return err
}

// GetSSOOptIn returns the tenant's provider row opted in to an instance provider.
func (t *tx) GetSSOOptIn(ctx context.Context, instanceID string) (*core.SSOProvider, error) {
	b := t.builder("sso_providers").Select(ssoProviderColumns...).Where("instance_provider_id = ?", instanceID).Limit(1)
	q, args := b.SelectQuery()
	p, err := scanSSOProvider(t.ex.QueryRowContext(ctx, q, args...))
	if core.IsKind(err, core.KindNotFound) {
		return nil, core.NotFound("this tenant has not opted in to instance provider %q", instanceID)
	}
	if err != nil {
		return nil, err
	}
	return &p, t.fillInstance(ctx, &p)
}

// fillInstance gives an opt-in row its instance provider's settings.
func (t *tx) fillInstance(ctx context.Context, p *core.SSOProvider) error {
	if p.Instance == nil {
		return nil
	}
	b := t.builder("instance_sso_providers").Select(instanceSSOColumns...).Where("id = ?", p.Instance.ID).Limit(1)
	q, args := b.SelectQuery()
	i, err := scanInstanceSSO(t.ex.QueryRowContext(ctx, q, args...))
	if core.IsKind(err, core.KindNotFound) {
		p.Enabled = false
		return nil
	}
	if err != nil {
		return err
	}
	i.Fill(p)
	return nil
}

// instanceIDOf is the instance provider a row opts in to, or "".
func instanceIDOf(p *core.SSOProvider) string {
	if p.Instance == nil {
		return ""
	}
	return p.Instance.ID
}

// ownSecret is the secret a provider row stores: its own, or none for an
// opt-in, whose secret stays with the instance provider.
func ownSecret(p *core.SSOProvider) (sealed, nonce, hint string) {
	if p.Instance != nil {
		return "", "", ""
	}
	return p.SealedSecret, p.SecretNonce, p.SecretHint
}

var _ store.SSOTx = (*tx)(nil)
