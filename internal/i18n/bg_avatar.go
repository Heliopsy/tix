// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

func init() {
	register(Bulgarian, map[string]string{ // #nosec G101 -- interface text keyed by its English, not credentials
		// Actor pictures, on Settings and the actor screen.
		"Picture": "Снимка",
		"Drawn instead of the monogram wherever this name appears. A PNG, JPEG or WebP image of at most 1 MiB and 4096 pixels on each side. It is cropped to its centre square and stored as a 128 pixel PNG, so its metadata, such as where a photo was taken, is not kept.": "Показва се вместо монограма навсякъде, където се появява това име. Изображение PNG, JPEG или WebP до 1 MiB и до 4096 пиксела на всяка страна. Изрязва се до централния квадрат и се пази като PNG от 128 пиксела, така че метаданните му, например къде е направена снимката, не се пазят.",
		"PNG, JPEG or WebP, at most 1 MiB.": "PNG, JPEG или WebP, до 1 MiB.",
		"Remove picture":                    "Премахване на снимката",
		"The monogram is drawn again.":      "Отново се показва монограмът.",
		"picture saved":                     "снимката е запазена",
		"picture removed":                   "снимката е премахната",
	})
}
