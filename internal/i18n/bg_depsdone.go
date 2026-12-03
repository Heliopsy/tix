// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

func init() {
	register(Bulgarian, map[string]string{ // #nosec G101 -- interface text keyed by its English, not credentials
		"finishing it waits on open dependencies": "завършването ѝ чака незавършени зависимости",
		"reopening it waits on open dependencies": "повторното ѝ отваряне чака незавършени зависимости",
	})
}
