// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

func init() {
	register(Bulgarian, map[string]string{ // #nosec G101 -- interface text keyed by its English, not credentials
		"New handle": "Нов псевдоним",
		"Its tasks, tokens, keys and history follow it. Comments that mention the old handle and saved filters that name it keep the old text.": "Задачите, токените, ключовете и историята му го следват. Коментарите, които споменават стария псевдоним, и запазените филтри, които го назовават, запазват стария текст.",
		"handle changed": "псевдонимът е сменен",
	})
}
