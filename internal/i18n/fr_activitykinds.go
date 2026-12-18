// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

// The kinds of record the activity filter offers, and its filter chip.
func init() {
	register(French, map[string]string{
		"Project access":            "Accès aux projets",
		"Field values":              "Valeurs de champs",
		"Board views":               "Vues du tableau",
		"Invitations":               "Invitations",
		"People and agents":         "Personnes et agents",
		"Second factors":            "Seconds facteurs",
		"Single sign-on identities": "Identités d’authentification unique",
		"Single sign-on providers":  "Fournisseurs d’authentification unique",
		"SCIM settings":             "Paramètres SCIM",
		"SCIM groups":               "Groupes SCIM",
		"App pairings":              "Appairages de l’application",
		"Calendar feeds":            "Flux d’agenda",
		"Sync sources":              "Sources de synchronisation",
		"filter %s":                 "filtre %s",
	})
}
