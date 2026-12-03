// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

func init() {
	register(French, map[string]string{ // #nosec G101 -- interface text keyed by its English, not credentials
		"finishing it waits on open dependencies": "la terminer attend des dépendances ouvertes",
		"reopening it waits on open dependencies": "la rouvrir attend des dépendances ouvertes",
	})
}
