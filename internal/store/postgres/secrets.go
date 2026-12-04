// SPDX-License-Identifier: AGPL-3.0-or-later

package postgres

import (
	"context"

	"github.com/heliopsy/tix/internal/store"
)

// SetSecretSealer makes the store seal webhook and channel signing secrets
// at rest. It is called before the store is shared.
func (s *Store) SetSecretSealer(sealer store.SecretSealer) { s.sealer = sealer }

var _ store.SecretSealing = (*Store)(nil)

// sealSecret is the stored form of one row's signing secret.
func (t *tx) sealSecret(purpose, rowID, plain string) (string, error) {
	return store.SealSecret(t.store.sealer, store.SecretContext(purpose, t.scope.TenantID, rowID), plain)
}

// openSecret is the signing secret one row stores.
func (t *tx) openSecret(purpose, rowID, stored string) (string, error) {
	return store.OpenSecret(t.store.sealer, store.SecretContext(purpose, t.scope.TenantID, rowID), stored)
}

// SealStoredSecrets seals every webhook and channel signing secret of this
// tenant still stored in plaintext, returning how many it sealed. Without a
// sealer it seals nothing.
func (t *tx) SealStoredSecrets(ctx context.Context) (int, error) {
	if t.store.sealer == nil {
		return 0, nil
	}
	sealed := 0
	for _, table := range []struct{ name, purpose string }{
		{"webhook_endpoints", store.PurposeWebhookSecret},
		{"inbox_channels", store.PurposeChannelSecret},
	} {
		plain, err := t.plaintextSecrets(ctx, table.name)
		if err != nil {
			return sealed, err
		}
		for id, secret := range plain {
			stored, err := t.sealSecret(table.purpose, id, secret)
			if err != nil {
				return sealed, err
			}
			b := t.builder(table.name).Where(table.name+".id = ?", id).Set("secret", stored)
			if _, err := t.execUpdate(ctx, b, "sealing the signing secret of %q", id); err != nil {
				return sealed, err
			}
			sealed++
		}
	}
	return sealed, nil
}

// plaintextSecrets maps the rows of table whose secret is not sealed to it.
func (t *tx) plaintextSecrets(ctx context.Context, table string) (map[string]string, error) {
	rows, err := t.query(ctx, t.builder(table).Select(table+".id", table+".secret"), "reading signing secrets")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := map[string]string{}
	for rows.Next() {
		var id, secret string
		if err := rows.Scan(&id, &secret); err != nil {
			return nil, mapErr(err, "reading signing secrets")
		}
		if secret != "" && !store.IsSealed(secret) {
			out[id] = secret
		}
	}
	return out, mapRowsErr(rows, "reading signing secrets")
}
