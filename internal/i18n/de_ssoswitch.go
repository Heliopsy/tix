// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

func init() {
	register(German, map[string]string{
		// The sign-in screen a switch lands on when the session, signed in
		// through single sign-on, cannot carry into the tenant asked for.
		"You signed in through single sign-on, and that sign-in stays in the tenant it was made for. Sign in to this tenant to continue.": "Sie haben sich per Single Sign-on angemeldet, und diese Anmeldung bleibt in dem Mandanten, für den sie erfolgt ist. Melden Sie sich bei diesem Mandanten an, um fortzufahren.",
	})
}
