// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

func init() {
	register(German, map[string]string{ // #nosec G101 -- interface text keyed by its English, not credentials
		"New handle": "Neues Handle",
		"Its tasks, tokens, keys and history follow it. Comments that mention the old handle and saved filters that name it keep the old text.": "Aufgaben, Tokens, Schlüssel und Verlauf gehen mit. Kommentare, die das alte Handle erwähnen, und gespeicherte Filter, die es nennen, behalten den alten Text.",
		"handle changed": "Handle geändert",
	})
}
