// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

func init() {
	register(Bulgarian, map[string]string{ // #nosec G101 -- interface text keyed by its English, not credentials
		"Cannot scan it? Open this link on the phone.": "Не може да се сканира? Отворете тази връзка на телефона.",
		"Connect the mobile app":                       "Свържете мобилното приложение",
		"For the tix app, pair it instead: it scans a one-time code and gets this token without you copying the value.": "За приложението tix го сдвоете вместо това: то сканира еднократен код и получава този токен, без да копирате стойността.",
		"Mobile app":             "Мобилно приложение",
		"Pair the mobile app":    "Сдвоете мобилното приложение",
		"Pairing the mobile app": "Сдвояване на мобилното приложение",
		"Scan this with the tix app to connect it as %s with a token named %s.": "Сканирайте това с приложението tix, за да го свържете като %s с токен на име %s.",
		"Scan this with the tix app to sign it in as you.":                      "Сканирайте това с приложението tix, за да влезе като вас.",
		"Show the code":                          "Покажи кода",
		"Shows a code to scan with the tix app.": "Показва код за сканиране с приложението tix.",
		"The app's sign-in appears under Sessions once it has connected.":                                                                                                                                   "Влизането на приложението се появява в Сесии, след като се свърже.",
		"The code works once, for ten minutes, and holds no password or token. The app trades it for its own sign-in or token, which you revoke like any other.":                                            "Кодът работи веднъж, за десет минути, и не съдържа парола или токен. Приложението го разменя за собствено влизане или токен, които отменяте като всички други.",
		"The tix app scans a code and gets a token acting as %s, with the scopes you tick. The code works once, for ten minutes.":                                                                           "Приложението tix сканира код и получава токен, който действа като %s, с обхватите, които отметнете. Кодът работи веднъж, за десет минути.",
		"The tix app scans a code and signs in as you, without typing the address, the tenant or a password. The code works once, for ten minutes, and your second factor is still asked for on the phone.": "Приложението tix сканира код и влиза като вас, без да въвеждате адреса, тенанта или парола. Кодът работи веднъж, за десет минути, а вторият фактор пак се иска на телефона.",
		"The token appears under API tokens once the app has it.":                                                                                                                                           "Токенът се появява в API токени, след като приложението го получи.",
		"This browser is signed in with an API token, which cannot sign a person in elsewhere. Sign in to pair the app.":                                                                                    "Този браузър е влязъл с API токен, който не може да вписва човек другаде. Влезте, за да сдвоите приложението.",
		"The code could not be drawn here. Open the link below on the phone instead.":                                                                                                                       "Кодът не може да бъде изобразен тук. Отворете връзката по-долу на телефона.",
		"Works once, until %s": "Работи веднъж, до %s",
		"mobile and the date":  "mobile и датата",
	})
}
