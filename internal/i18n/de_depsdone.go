// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

func init() {
	register(German, map[string]string{ // #nosec G101 -- interface text keyed by its English, not credentials
		"finishing it waits on open dependencies": "das Erledigen wartet auf offene Abhängigkeiten",
		"reopening it waits on open dependencies": "das Wiederöffnen wartet auf offene Abhängigkeiten",
	})
}
