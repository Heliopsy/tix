// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

// The kinds of record the activity filter offers, and its filter chip.
func init() {
	register(German, map[string]string{
		"Project access":            "Projektzugriff",
		"Field values":              "Feldwerte",
		"Board views":               "Boardansichten",
		"Invitations":               "Einladungen",
		"People and agents":         "Personen und Agenten",
		"Second factors":            "Zweite Faktoren",
		"Single sign-on identities": "Single-Sign-on-Identitäten",
		"Single sign-on providers":  "Single-Sign-on-Anbieter",
		"SCIM settings":             "SCIM-Einstellungen",
		"SCIM groups":               "SCIM-Gruppen",
		"App pairings":              "App-Kopplungen",
		"Calendar feeds":            "Kalender-Feeds",
		"Sync sources":              "Synchronisierungsquellen",
		"filter %s":                 "Filter %s",
	})
}
