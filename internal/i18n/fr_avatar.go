// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

func init() {
	register(French, map[string]string{ // #nosec G101 -- interface text keyed by its English, not credentials
		// Actor pictures, on Settings and the actor screen.
		"Picture": "Photo",
		"Drawn instead of the monogram wherever this name appears. A PNG, JPEG or WebP image of at most 1 MiB and 4096 pixels on each side. It is cropped to its centre square and stored as a 128 pixel PNG, so its metadata, such as where a photo was taken, is not kept.": "Affichée à la place du monogramme partout où ce nom apparaît. Une image PNG, JPEG ou WebP d’au plus 1 Mio et 4096 pixels de côté. Elle est recadrée sur son carré central et enregistrée en PNG de 128 pixels, ses métadonnées, comme le lieu de la prise de vue, ne sont donc pas conservées.",
		"PNG, JPEG or WebP, at most 1 MiB.": "PNG, JPEG ou WebP, 1 Mio au plus.",
		"Remove picture":                    "Retirer la photo",
		"The monogram is drawn again.":      "Le monogramme est de nouveau affiché.",
		"picture saved":                     "photo enregistrée",
		"picture removed":                   "photo retirée",
	})
}
