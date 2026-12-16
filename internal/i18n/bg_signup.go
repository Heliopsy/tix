// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

func init() {
	register(Bulgarian, map[string]string{ // #nosec G101 -- interface text keyed by its English, not credentials
		// Self-service sign-up.
		"Create an account":        "Създаване на акаунт",
		"Create account":           "Създай акаунт",
		"No account yet?":          "Още нямате акаунт?",
		"Already have an account?": "Вече имате акаунт?",
		"New accounts join this tenant with the role %s. An administrator can change it later.":                          "Новите акаунти се присъединяват към този тенант с ролята %s. Администратор може да я промени по-късно.",
		"Only addresses at these domains can sign up: %s":                                                                "Могат да се регистрират само адреси в тези домейни: %s",
		"Optional. Left empty, it is taken from your address. If it is in use, a number is added.":                       "По избор. Ако остане празно, се взема от адреса ви. Ако е заето, се добавя число.",
		"If that address was not registered already, your account is ready. Sign in with it and the password you chose.": "Ако този адрес не е бил регистриран досега, акаунтът ви е готов. Влезте с него и паролата, която избрахте.",
		"Self sign-up is on: anyone who can reach this server can create an account here with the role %s.":              "Саморегистрацията е включена: всеки, който достига до този сървър, може да създаде акаунт тук с ролята %s.",
	})
}
