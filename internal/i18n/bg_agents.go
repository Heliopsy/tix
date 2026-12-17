// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

func init() {
	register(Bulgarian, map[string]string{ // #nosec G101 -- interface text keyed by its English, not credentials
		"A token lets a script, the command line or an agent act as you, with the scopes you choose and never more than you may do yourself. Your agents' tokens are listed beside yours.": "Токенът позволява на скрипт, командния ред или агент да действа от ваше име, с обхватите, които изберете, и никога повече от това, което можете вие. Токените на вашите агенти са изброени до вашите.",
		"An agent is a service account for a script or an AI agent. It has no password: it works through the tokens you issue it, and those never do more than you may.":                   "Агентът е служебен акаунт за скрипт или AI агент. Той няма парола: работи чрез токените, които му издавате, и те никога не правят повече от това, което можете вие.",
		"Agents":       "Агенти",
		"Create agent": "Създай агент",
		"Hand over":    "Предай",
		"Hand over %s": "Предай %s",
		"Issue, rotate and revoke your tokens and your agents' tokens.": "Издавайте, сменяйте и отменяйте своите токени и токените на агентите си.",
		"Manage tokens":                         "Управление на токени",
		"New agent":                             "Нов агент",
		"Nobody: the tenant's admins manage it": "Никой: управляват го администраторите на тенанта",
		"The agent's tokens answer to the new owner from their next request: they never do more than that person may, and they stop while that person is disabled or leaves.": "Токените на агента отговарят на новия собственик от следващата си заявка: никога не правят повече от това, което може този човек, и спират, докато той е деактивиран или напусне.",
		"The token acts as %s.":                                   "Токенът действа като %s.",
		"This lists your tokens and those of the agents you own.": "Тук са вашите токени и тези на агентите, които притежавате.",
		"You own the agents you create: you issue, rotate and revoke their tokens, and they stop when your access does. An admin can hand an agent to somebody else.": "Притежавате агентите, които създавате: издавате, сменяте и отменяте токените им, а те спират, когато спре вашият достъп. Администратор може да предаде агент на някой друг.",
		"Your API tokens":   "Вашите API токени",
		"agent created":     "агентът е създаден",
		"agent handed over": "агентът е предаден",
	})
}
