// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

// The access explanation screen: the question, the verdict and the factors.
func init() {
	register(Bulgarian, map[string]string{ // #nosec G101 -- interface text keyed by its English, not credentials
		"Access":                 "Достъп",
		"Why can they see this?": "Защо виждат това?",
		"Ask whether a person, an agent or a token may read or change a task or project. The answer is the one the real request would get, with every grant, ceiling, mode and token setting that decided it.": "Попитайте дали човек, агент или токен може да чете или променя задача или проект. Отговорът е същият, който би получила истинската заявка, заедно с всяко право, таван, режим и настройка на токена, които са го решили.",
		"The question":                      "Въпросът",
		"Who":                               "Кой",
		"you; or a handle, or token:NAME":   "вие; или потребителско име, или token:ИМЕ",
		"Task or project":                   "Задача или проект",
		"a task reference or a project key": "референция на задача или ключ на проект",
		"read":                              "четене",
		"Explain":                           "Обясни",
		"Anybody explains themselves. Explaining somebody else needs a tenant admin, a manager of the project, or the agent's owner, and is recorded in the activity log.": "Всеки може да обясни собствения си достъп. Обяснението за някой друг изисква администратор на тенанта, мениджър на проекта или собственика на агента и се записва в дневника на активността.",
		"No answer":           "Няма отговор",
		"The answer":          "Отговорът",
		"token %s":            "токен %s",
		"Explained as %s.":    "Обяснено като %s.",
		"Refused by %s":       "Отказано от %s",
		"Would change it":     "Би го променило",
		"from %s":             "от %s",
		"would change it: %s": "би го променило: %s",
		"verdict allowed":     "разрешено",
		"verdict refused":     "отказано",
		"verdict hidden":      "скрито",
		"outcome allows":      "разрешава",
		"outcome passes":      "минава",
		"outcome refuses":     "отказва",
		"outcome notes":       "отбелязва",
		"outcome off":         "изключено",
	})
}
