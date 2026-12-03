// SPDX-License-Identifier: AGPL-3.0-or-later

package store

import (
	"strings"

	"github.com/heliopsy/tix/internal/core"
)

// SecretSealer encrypts a secret the server has to read back, bound to
// context, the additional authenticated data. auth.Sealer is one.
type SecretSealer interface {
	Seal(context, secret string) (ciphertext, nonce string, err error)
	Open(context, ciphertext, nonce string) (string, error)
}

// SecretSealing is a store that seals the signing secrets of webhook
// endpoints and personal channels at rest once given a sealer.
type SecretSealing interface {
	// SetSecretSealer makes the store seal those secrets as it writes them and
	// open them as it reads them. It is called before the store is shared.
	SetSecretSealer(SecretSealer)
}

// sealedPrefix marks a stored secret as sealed rather than plaintext. A
// secret written before sealing, or by a server with no key, has none.
const sealedPrefix = "$tix-sealed$v1$"

// Purposes a stored secret is sealed for, each bound with its tenant and row
// so a ciphertext copied into another row, table or tenant does not open.
//
// #nosec G101 -- purpose labels for the sealing context, not credentials.
const (
	PurposeWebhookSecret = "webhook-secret"
	PurposeChannelSecret = "inbox-channel-secret"
)

// SecretContext is the additional authenticated data of one row's secret.
func SecretContext(purpose, tenantID, rowID string) string {
	return purpose + "\x00" + tenantID + "\x00" + rowID
}

// IsSealed reports whether a stored secret is sealed.
func IsSealed(stored string) bool { return strings.HasPrefix(stored, sealedPrefix) }

// SealSecret returns the form to store plain in: sealed under s for context,
// or plain itself when there is no sealer or nothing to seal.
func SealSecret(s SecretSealer, context, plain string) (string, error) {
	if s == nil || plain == "" {
		return plain, nil
	}
	ciphertext, nonce, err := s.Seal(context, plain)
	if err != nil {
		return "", core.Internal("sealing a signing secret").Wrap(err)
	}
	return sealedPrefix + nonce + "$" + ciphertext, nil
}

// OpenSecret returns the secret a stored value holds: a plaintext one as it
// is, a sealed one opened under s for context.
func OpenSecret(s SecretSealer, context, stored string) (string, error) {
	rest, ok := strings.CutPrefix(stored, sealedPrefix)
	if !ok {
		return stored, nil
	}
	if s == nil {
		return "", core.Internal("a signing secret is sealed and this server has no key to open it; " +
			"set auth.totp_key (TIX_AUTH_TOTP_KEY) to the key it was sealed under")
	}
	nonce, ciphertext, ok := strings.Cut(rest, "$")
	if !ok {
		return "", core.Internal("a stored signing secret is malformed")
	}
	plain, err := s.Open(context, ciphertext, nonce)
	if err != nil {
		return "", core.Internal("a stored signing secret does not open for its row").Wrap(err)
	}
	return plain, nil
}
