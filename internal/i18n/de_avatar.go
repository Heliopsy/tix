// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

func init() {
	register(German, map[string]string{ // #nosec G101 -- interface text keyed by its English, not credentials
		// Actor pictures, on Settings and the actor screen.
		"Picture": "Bild",
		"Drawn instead of the monogram wherever this name appears. A PNG, JPEG or WebP image of at most 1 MiB and 4096 pixels on each side. It is cropped to its centre square and stored as a 128 pixel PNG, so its metadata, such as where a photo was taken, is not kept.": "Wird überall, wo dieser Name erscheint, statt des Monogramms gezeigt. Ein PNG-, JPEG- oder WebP-Bild von höchstens 1 MiB und 4096 Pixeln je Seite. Es wird auf das mittlere Quadrat zugeschnitten und als PNG mit 128 Pixeln gespeichert, seine Metadaten, etwa wo ein Foto aufgenommen wurde, werden also nicht aufbewahrt.",
		"PNG, JPEG or WebP, at most 1 MiB.": "PNG, JPEG oder WebP, höchstens 1 MiB.",
		"Remove picture":                    "Bild entfernen",
		"The monogram is drawn again.":      "Das Monogramm wird wieder gezeigt.",
		"picture saved":                     "Bild gespeichert",
		"picture removed":                   "Bild entfernt",
	})
}
