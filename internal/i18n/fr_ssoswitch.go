// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

func init() {
	register(French, map[string]string{
		// The sign-in screen a switch lands on when the session, signed in
		// through single sign-on, cannot carry into the tenant asked for.
		"You signed in through single sign-on, and that sign-in stays in the tenant it was made for. Sign in to this tenant to continue.": "Vous vous êtes connecté par authentification unique, et cette connexion reste dans l’espace pour lequel elle a été faite. Connectez-vous à cet espace pour continuer.",
	})
}
