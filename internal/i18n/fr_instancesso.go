// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

// Instance sign-in providers: the activity words.
func init() {
	register(French, map[string]string{ // #nosec G101 -- interface text keyed by its English, not credentials
		"Instance sign-in providers":               "Fournisseurs de connexion de l’instance",
		"activity\x04an instance sign-in provider": "un fournisseur de connexion de l’instance",
		"activity\x04instance sign-in providers":   "fournisseurs de connexion de l’instance",
		"SSO instance create":                      "Fournisseur de l’instance : création",
		"SSO instance update":                      "Fournisseur de l’instance : mise à jour",
		"SSO instance delete":                      "Fournisseur de l’instance : suppression",
		"SSO instance opt in":                      "Fournisseur de l’instance : adhésion",
		"SSO instance mapping":                     "Fournisseur de l’instance : correspondance des groupes",
		"SSO instance opt out":                     "Fournisseur de l’instance : retrait",
	})
}
