// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

func init() {
	register(French, map[string]string{ // #nosec G101 -- interface text keyed by its English, not credentials
		"New handle": "Nouvel identifiant",
		"Its tasks, tokens, keys and history follow it. Comments that mention the old handle and saved filters that name it keep the old text.": "Ses tâches, jetons, clés et son historique le suivent. Les commentaires qui mentionnent l'ancien identifiant et les filtres enregistrés qui le nomment gardent l'ancien texte.",
		"handle changed": "identifiant modifié",
	})
}
