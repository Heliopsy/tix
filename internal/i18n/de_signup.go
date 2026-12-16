// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

func init() {
	register(German, map[string]string{ // #nosec G101 -- interface text keyed by its English, not credentials
		// Self-service sign-up.
		"Create an account":        "Konto erstellen",
		"Create account":           "Konto anlegen",
		"No account yet?":          "Noch kein Konto?",
		"Already have an account?": "Schon ein Konto?",
		"New accounts join this tenant with the role %s. An administrator can change it later.":                          "Neue Konten treten diesem Mandanten mit der Rolle %s bei. Ein Administrator kann sie später ändern.",
		"Only addresses at these domains can sign up: %s":                                                                "Nur Adressen dieser Domains können sich registrieren: %s",
		"Optional. Left empty, it is taken from your address. If it is in use, a number is added.":                       "Optional. Leer gelassen, wird es aus Ihrer Adresse gebildet. Ist es vergeben, wird eine Zahl angehängt.",
		"If that address was not registered already, your account is ready. Sign in with it and the password you chose.": "Falls diese Adresse noch nicht registriert war, ist Ihr Konto bereit. Melden Sie sich damit und mit dem gewählten Passwort an.",
		"Self sign-up is on: anyone who can reach this server can create an account here with the role %s.":              "Selbstregistrierung ist aktiv: Wer diesen Server erreicht, kann hier ein Konto mit der Rolle %s erstellen.",
	})
}
