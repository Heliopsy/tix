// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

// Instance sign-in providers: the screens, their messages and the activity words.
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
		"Add :level after the role, as in contractors=member:internal, to give the group an access level ceiling as well.": "Ajoutez :niveau après le rôle, comme contractors=member:internal, pour donner aussi au groupe un plafond de niveau d’accès.",
		"Add an instance provider": "Ajouter un fournisseur de l’instance",
		"An OIDC or GitHub provider defined once for every tenant. A tenant with the instance-sso flag on opts in on its Single sign-on screen and maps the provider's groups to its own roles, ceilings and project grants.": "Un fournisseur OIDC ou GitHub défini une fois pour tous les locataires. Un locataire avec le drapeau instance-sso activé y adhère depuis son écran d’authentification unique et fait correspondre les groupes du fournisseur à ses propres rôles, plafonds et droits sur les projets.",
		"Edit the opt-in to %s":                      "Modifier l’adhésion à %s",
		"Every tenant configures its own providers.": "Chaque locataire configure ses propres fournisseurs.",
		"Every tenant that opted in is opted out first: sign-ins through it stop, the roles its mappings set go back and the ceilings and project grants they wrote are cleared, each recorded in that tenant's audit log.": "Chaque locataire qui y a adhéré en est d’abord retiré : les connexions par ce fournisseur cessent, les rôles fixés par ses correspondances sont rétablis et les plafonds et droits sur les projets qu’elles ont écrits sont effacés, chaque fois consigné dans le journal d’audit du locataire.",
		"Groups to project grants": "Groupes vers droits sur les projets",
		"Instance providers":       "Fournisseurs de l’instance",
		"No instance providers":    "Aucun fournisseur de l’instance",
		"One group=project:role per line, for example eng=web:member, or eng=web:member:internal with a ceiling. A person in the group gets that grant on the project at every sign-in here, and loses it when they leave the group. A grant set by hand is never replaced.": "Un groupe=projet:rôle par ligne, par exemple eng=web:member, ou eng=web:member:internal avec un plafond. Une personne du groupe reçoit ce droit sur le projet à chaque connexion ici, et le perd en quittant le groupe. Un droit fixé à la main n’est jamais remplacé.",
		"One group=role per line, for example corp-admins=admin. A person in a mapped group gets the highest role mapped, at every sign-in here. A role set by hand is never replaced.":                                                                                      "Un groupe=rôle par ligne, par exemple corp-admins=admin. Une personne d’un groupe associé reçoit le rôle le plus élevé associé, à chaque connexion ici. Un rôle fixé à la main n’est jamais remplacé.",
		"Opt in":         "Adhérer",
		"Opt in to %s":   "Adhérer à %s",
		"Opt out of %s":  "Se retirer de %s",
		"Opt out of %s?": "Se retirer de %s ?",
		"Providers the instance operator defines once for every tenant. Opting in adds one as a Sign in with button here, and this tenant alone decides what its groups mean: roles, ceilings and project grants. No other tenant sees this tenant's opt-in or mapping.": "Des fournisseurs que l’opérateur de l’instance définit une fois pour tous les locataires. Adhérer ajoute ici un bouton de connexion, et ce locataire seul décide de ce que ses groupes signifient : rôles, plafonds et droits sur les projets. Aucun autre locataire ne voit cette adhésion ni sa correspondance.",
		"Register this address as the redirect URL, and the same path on every tenant domain that will use the provider:":                                                                                                                                                "Enregistrez cette adresse comme URL de redirection, ainsi que le même chemin sur chaque domaine de locataire qui utilisera le fournisseur :",
		"Register this tenant's redirect URL with the provider too, if the instance operator has not:":                                                                                                                                                                   "Enregistrez aussi l’URL de redirection de ce locataire auprès du fournisseur, si l’opérateur ne l’a pas fait :",
		"Save opt-in": "Enregistrer l’adhésion",
		"Sealed with the server's key as soon as it is saved and never shown again, to tenants least of all. Leave it blank when editing to keep the stored one.": "Scellé avec la clé du serveur dès l’enregistrement et jamais réaffiché, surtout pas aux locataires. Laissez vide en modification pour garder celui enregistré.",
		"Second factor amr or acr values, comma separated": "Valeurs amr ou acr du second facteur, séparées par des virgules",
		"Sign-ins through it stop at once. Every role its mapping set goes back to the role held before, and every ceiling and project grant it wrote is cleared. Roles, ceilings and grants set by hand stay.": "Les connexions par ce fournisseur cessent aussitôt. Chaque rôle fixé par sa correspondance revient au rôle d’avant, et chaque plafond et droit sur un projet qu’elle a écrit est effacé. Les rôles, plafonds et droits fixés à la main restent.",
		"The instance operator has not defined any providers for tenants to opt in to.": "L’opérateur de l’instance n’a défini aucun fournisseur auquel les locataires puissent adhérer.",
		"instance provider added":            "fournisseur de l’instance ajouté",
		"instance provider opt-in saved":     "adhésion enregistrée",
		"instance provider removed":          "fournisseur de l’instance supprimé",
		"instance provider saved":            "fournisseur de l’instance enregistré",
		"not opted in":                       "pas d’adhésion",
		"opted in":                           "adhésion active",
		"opted out of the instance provider": "retiré du fournisseur de l’instance",
	})
}
