// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

func init() {
	register(French, map[string]string{ // #nosec G101 -- interface text keyed by its English, not credentials
		// Self-service sign-up.
		"Create an account":        "Créer un compte",
		"Create account":           "Créer le compte",
		"No account yet?":          "Pas encore de compte ?",
		"Already have an account?": "Vous avez déjà un compte ?",
		"New accounts join this tenant with the role %s. An administrator can change it later.":                          "Les nouveaux comptes rejoignent cet espace avec le rôle %s. Un administrateur peut le changer plus tard.",
		"Only addresses at these domains can sign up: %s":                                                                "Seules les adresses de ces domaines peuvent s'inscrire : %s",
		"Optional. Left empty, it is taken from your address. If it is in use, a number is added.":                       "Facultatif. Laissé vide, il est tiré de votre adresse. S'il est pris, un nombre est ajouté.",
		"If that address was not registered already, your account is ready. Sign in with it and the password you chose.": "Si cette adresse n'était pas encore enregistrée, votre compte est prêt. Connectez-vous avec elle et le mot de passe choisi.",
		"Self sign-up is on: anyone who can reach this server can create an account here with the role %s.":              "L'inscription libre est activée : toute personne qui atteint ce serveur peut créer un compte ici avec le rôle %s.",
	})
}
