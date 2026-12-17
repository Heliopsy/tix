// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"testing"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// The ext- prefix names an import's placeholders, so no other path may name
// an actor with it; the pickers move a person's name out of it instead.
func TestThePlaceholderPrefixIsReserved(t *testing.T) {
	f := newSelfFixture(t)
	_, err := f.l.CreateAgent(authContext(f.ada), core.CreateAgentInput{Handle: "ext-jane"})
	wantRefused(t, "an agent under ext-", err, core.KindConflict, "")
	_, err = f.l.CreateUser(authContext(f.shell), core.CreateUserInput{Email: "x@example.com", Handle: "Ext-Jane"})
	wantRefused(t, "a person under Ext-", err, core.KindConflict, "")
	ctx := context.Background()
	if err := f.l.store.View(ctx, f.scope, func(tx store.Tx) error {
		sso, err := freeHandleNear(ctx, tx, "ext-jane", "")
		if err != nil || sso != "ext_jane" {
			t.Errorf("sso picker for ext-jane = %q, %v; want ext_jane", sso, err)
		}
		scim, err := freeHandle(ctx, tx, "ext-jane@example.com")
		if err != nil || scim != "ext_jane" {
			t.Errorf("scim picker for ext-jane = %q, %v; want ext_jane", scim, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
