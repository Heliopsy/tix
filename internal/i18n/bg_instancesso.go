// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

// Instance sign-in providers: the screens, their messages and the activity words.
func init() {
	register(Bulgarian, map[string]string{ // #nosec G101 -- interface text keyed by its English, not credentials
		"Instance sign-in providers":               "Доставчици на вход за инсталацията",
		"activity\x04an instance sign-in provider": "доставчик на вход за инсталацията",
		"activity\x04instance sign-in providers":   "доставчици на вход за инсталацията",
		"SSO instance create":                      "Доставчик за инсталацията: създаване",
		"SSO instance update":                      "Доставчик за инсталацията: обновяване",
		"SSO instance delete":                      "Доставчик за инсталацията: изтриване",
		"SSO instance opt in":                      "Доставчик за инсталацията: включване",
		"SSO instance mapping":                     "Доставчик за инсталацията: съответствие на групи",
		"SSO instance opt out":                     "Доставчик за инсталацията: изключване",
		"Add :level after the role, as in contractors=member:internal, to give the group an access level ceiling as well.": "Добавете :ниво след ролята, например contractors=member:internal, за да дадете на групата и таван на нивото на достъп.",
		"Add an instance provider": "Добави доставчик за инсталацията",
		"An OIDC or GitHub provider defined once for every tenant. A tenant with the instance-sso flag on opts in on its Single sign-on screen and maps the provider's groups to its own roles, ceilings and project grants.": "Доставчик OIDC или GitHub, зададен веднъж за всички тенанти. Тенант с включен флаг instance-sso се присъединява от екрана си за единен вход и свързва групите на доставчика със свои роли, тавани и права по проекти.",
		"Edit the opt-in to %s":                      "Промени присъединяването към %s",
		"Every tenant configures its own providers.": "Всеки тенант настройва свои доставчици.",
		"Every tenant that opted in is opted out first: sign-ins through it stop, the roles its mappings set go back and the ceilings and project grants they wrote are cleared, each recorded in that tenant's audit log.": "Първо всеки присъединен тенант се изключва: входът през доставчика спира, зададените от съответствията роли се връщат, а записаните тавани и права по проекти се изчистват, всяко отбелязано в одитния дневник на тенанта.",
		"Groups to project grants": "Групи към права по проекти",
		"Instance providers":       "Доставчици за инсталацията",
		"No instance providers":    "Няма доставчици за инсталацията",
		"One group=project:role per line, for example eng=web:member, or eng=web:member:internal with a ceiling. A person in the group gets that grant on the project at every sign-in here, and loses it when they leave the group. A grant set by hand is never replaced.": "По едно група=проект:роля на ред, например eng=web:member или eng=web:member:internal с таван. Човек от групата получава това право по проекта при всеки вход тук и го губи, когато напусне групата. Право, зададено ръчно, никога не се заменя.",
		"One group=role per line, for example corp-admins=admin. A person in a mapped group gets the highest role mapped, at every sign-in here. A role set by hand is never replaced.":                                                                                      "По едно група=роля на ред, например corp-admins=admin. Човек от свързана група получава най-високата свързана роля при всеки вход тук. Роля, зададена ръчно, никога не се заменя.",
		"Opt in":         "Присъедини",
		"Opt in to %s":   "Присъединяване към %s",
		"Opt out of %s":  "Изключи се от %s",
		"Opt out of %s?": "Изключване от %s?",
		"Providers the instance operator defines once for every tenant. Opting in adds one as a Sign in with button here, and this tenant alone decides what its groups mean: roles, ceilings and project grants. No other tenant sees this tenant's opt-in or mapping.": "Доставчици, които операторът на инсталацията задава веднъж за всички тенанти. Присъединяването добавя бутон за вход тук, а само този тенант решава какво значат групите: роли, тавани и права по проекти. Никой друг тенант не вижда присъединяването или съответствията му.",
		"Register this address as the redirect URL, and the same path on every tenant domain that will use the provider:":                                                                                                                                                "Регистрирайте този адрес като адрес за връщане, както и същия път на всеки домейн на тенант, който ще ползва доставчика:",
		"Register this tenant's redirect URL with the provider too, if the instance operator has not:":                                                                                                                                                                   "Регистрирайте и адреса за връщане на този тенант при доставчика, ако операторът не го е направил:",
		"Save opt-in": "Запази присъединяването",
		"Sealed with the server's key as soon as it is saved and never shown again, to tenants least of all. Leave it blank when editing to keep the stored one.": "Запечатва се с ключа на сървъра веднага щом се запази и никога не се показва отново, най-малко на тенантите. Оставете го празно при промяна, за да запазите съхранения.",
		"Second factor amr or acr values, comma separated": "Стойности amr или acr за втори фактор, разделени със запетая",
		"Sign-ins through it stop at once. Every role its mapping set goes back to the role held before, and every ceiling and project grant it wrote is cleared. Roles, ceilings and grants set by hand stay.": "Входът през него спира веднага. Всяка роля, зададена от съответствията, се връща към предишната, а всеки записан таван и право по проект се изчиства. Ролите, таваните и правата, зададени ръчно, остават.",
		"The instance operator has not defined any providers for tenants to opt in to.": "Операторът на инсталацията не е задал доставчици, към които тенантите да се присъединят.",
		"instance provider added":            "доставчикът за инсталацията е добавен",
		"instance provider opt-in saved":     "присъединяването е запазено",
		"instance provider removed":          "доставчикът за инсталацията е премахнат",
		"instance provider saved":            "доставчикът за инсталацията е запазен",
		"not opted in":                       "не е присъединен",
		"opted in":                           "присъединен",
		"opted out of the instance provider": "изключено от доставчика за инсталацията",
	})
}
