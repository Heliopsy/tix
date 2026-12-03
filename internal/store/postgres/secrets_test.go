// SPDX-License-Identifier: AGPL-3.0-or-later

package postgres

import (
	"context"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/auth"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// storedSecret reads a row's secret column as it rests, past the sealer.
func storedSecret(t *testing.T, s *Store, scope core.TenantScope, table, id string) string {
	t.Helper()
	var out string
	err := s.View(context.Background(), scope, func(stx store.Tx) error {
		inner := stx.(*tx)
		q, args := inner.builder(table).Select(table+".secret").Where(table+".id = ?", id).Limit(1).SelectQuery()
		return inner.ex.QueryRowContext(context.Background(), q, args...).Scan(&out)
	})
	if err != nil {
		t.Fatalf("reading the stored secret of %s %s: %v", table, id, err)
	}
	return out
}

func testSealer(t *testing.T) *auth.Sealer {
	t.Helper()
	key, err := auth.NewTOTPKey()
	if err != nil {
		t.Fatal(err)
	}
	sealer, err := auth.NewSealer(key)
	if err != nil {
		t.Fatal(err)
	}
	return sealer
}

// Signing secrets written before the store had a sealer are sealed by the
// sweep, new ones are sealed as they are written, and every one reads back
// as the secret it was.
func TestSigningSecretsAreSealedAtRest(t *testing.T) {
	ctx := context.Background()
	s, clk := newStore(t)
	f := seed(t, s, clk, "acme")

	legacy := core.WebhookEndpoint{URL: "https://hooks.invalid/old", Secret: "old-webhook-secret", Active: true}
	channel := core.InboxChannel{ActorID: f.actor.ID, Name: "phone", URL: "https://ntfy.invalid/x",
		Secret: "old-channel-secret", Format: core.ChannelNtfy, Kinds: []core.InboxKind{core.InboxMention}, Active: true}
	if err := s.Update(ctx, f.scope, func(tx store.Tx) error {
		if err := tx.PutWebhook(ctx, &legacy); err != nil {
			return err
		}
		return tx.CreateInboxChannel(ctx, &channel)
	}); err != nil {
		t.Fatal(err)
	}
	if got := storedSecret(t, s, f.scope, "webhook_endpoints", legacy.ID); got != legacy.Secret {
		t.Fatalf("without a sealer the secret rests as %q, want it as given", got)
	}

	s.SetSecretSealer(testSealer(t))
	var sealed int
	if err := s.Update(ctx, f.scope, func(tx store.Tx) error {
		var err error
		sealed, err = tx.SealStoredSecrets(ctx)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if sealed != 2 {
		t.Errorf("the sweep sealed %d secrets, want 2", sealed)
	}
	fresh := core.WebhookEndpoint{URL: "https://hooks.invalid/new", Secret: "new-webhook-secret", Active: true}
	if err := s.Update(ctx, f.scope, func(tx store.Tx) error { return tx.PutWebhook(ctx, &fresh) }); err != nil {
		t.Fatal(err)
	}
	for _, row := range []struct{ table, id, secret string }{
		{"webhook_endpoints", legacy.ID, legacy.Secret},
		{"inbox_channels", channel.ID, channel.Secret},
		{"webhook_endpoints", fresh.ID, fresh.Secret},
	} {
		if got := storedSecret(t, s, f.scope, row.table, row.id); !store.IsSealed(got) || strings.Contains(got, row.secret) {
			t.Errorf("%s %s rests as %q, want it sealed", row.table, row.id, got)
		}
	}

	if err := s.View(ctx, f.scope, func(tx store.Tx) error {
		hooks, err := tx.ListWebhooks(ctx)
		if err != nil {
			return err
		}
		got, err := tx.GetWebhook(ctx, legacy.ID)
		if err != nil {
			return err
		}
		ch, err := tx.GetInboxChannel(ctx, channel.ID)
		if err != nil {
			return err
		}
		if len(hooks) != 2 || hooks[0].Secret != legacy.Secret || hooks[1].Secret != fresh.Secret ||
			got.Secret != legacy.Secret || ch.Secret != channel.Secret {
			t.Errorf("read back %+v, %+v and %+v", hooks, got, ch)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	if err := s.Update(ctx, f.scope, func(tx store.Tx) error {
		n, err := tx.SealStoredSecrets(ctx)
		if n != 0 {
			t.Errorf("a second sweep sealed %d secrets, want none", n)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
}

// A sealed secret copied into another row does not open there.
func TestASealedSigningSecretOpensOnlyInItsOwnRow(t *testing.T) {
	ctx := context.Background()
	s, clk := newStore(t)
	f := seed(t, s, clk, "acme")
	s.SetSecretSealer(testSealer(t))
	a := core.WebhookEndpoint{URL: "https://hooks.invalid/a", Secret: "secret-a", Active: true}
	b := core.WebhookEndpoint{URL: "https://hooks.invalid/b", Secret: "secret-b", Active: true}
	if err := s.Update(ctx, f.scope, func(tx store.Tx) error {
		if err := tx.PutWebhook(ctx, &a); err != nil {
			return err
		}
		return tx.PutWebhook(ctx, &b)
	}); err != nil {
		t.Fatal(err)
	}
	moved := storedSecret(t, s, f.scope, "webhook_endpoints", a.ID)
	if err := s.Update(ctx, f.scope, func(stx store.Tx) error {
		inner := stx.(*tx)
		_, err := inner.execUpdate(ctx, inner.builder("webhook_endpoints").Where("id = ?", b.ID).Set("secret", moved),
			"moving a secret")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	err := s.View(ctx, f.scope, func(tx store.Tx) error {
		_, err := tx.GetWebhook(ctx, b.ID)
		return err
	})
	if err == nil {
		t.Fatal("a secret sealed for one webhook opened in another's row")
	}
}
