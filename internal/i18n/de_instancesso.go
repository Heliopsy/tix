// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

// Instance sign-in providers: the activity words.
func init() {
	register(German, map[string]string{ // #nosec G101 -- interface text keyed by its English, not credentials
		"Instance sign-in providers":               "Anmeldeanbieter der Instanz",
		"activity\x04an instance sign-in provider": "einen Anmeldeanbieter der Instanz",
		"activity\x04instance sign-in providers":   "Anmeldeanbieter der Instanz",
		"SSO instance create":                      "Instanz-Anbieter: anlegen",
		"SSO instance update":                      "Instanz-Anbieter: aktualisieren",
		"SSO instance delete":                      "Instanz-Anbieter: löschen",
		"SSO instance opt in":                      "Instanz-Anbieter: beitreten",
		"SSO instance mapping":                     "Instanz-Anbieter: Gruppenzuordnung",
		"SSO instance opt out":                     "Instanz-Anbieter: austreten",
	})
}
