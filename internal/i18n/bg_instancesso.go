// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

// Instance sign-in providers: the activity words.
func init() {
	register(Bulgarian, map[string]string{ // #nosec G101 -- interface text keyed by its English, not credentials
		"Instance sign-in providers":               "Доставчици на вход за инсталацията",
		"activity\x04an instance sign-in provider": "доставчик на вход за инсталацията",
		"activity\x04instance sign-in providers":   "доставчици на вход за инсталацията",
		"SSO instance create":                      "Доставчик за инсталацията: създаване",
		"SSO instance update":                      "Доставчик за инсталацията: обновяване",
		"SSO instance delete":                      "Доставчик за инсталацията: изтриване",
		"SSO instance opt in":                      "Доставчик за инсталацията: включване",
		"SSO instance mapping":                     "Доставчик за инсталацията: съответствие на групи",
		"SSO instance opt out":                     "Доставчик за инсталацията: изключване",
	})
}
