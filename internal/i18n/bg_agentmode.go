// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

// Agent visibility modes: the mode names, the pickers and their messages.
func init() {
	register(Bulgarian, map[string]string{ // #nosec G101 -- interface text keyed by its English, not credentials
		"Visibility":           "Видимост",
		"Visibility of %s":     "Видимост на %s",
		"visibility grant":     "според правата",
		"visibility claimable": "само за поемане",
		"visibility assigned":  "само възложените",
		"visibility saved":     "видимостта е запазена",
		"Sees only what this visibility mode allows": "Вижда само каквото позволява този режим на видимост",
		"A visibility mode keeps the agent to a slice of what its grants and ceilings allow. Under either narrow mode it still sees the tasks it holds a claim on and the tasks it created.":                                                                                                            "Режимът на видимост ограничава агента до част от онова, което правата и таваните му позволяват. И при двата тесни режима той вижда задачите, които е поел, и задачите, които е създал.",
		"Grant sees whatever its grants and ceilings allow. Claimable sees only the tasks open to a claim right now, assigned only the tasks assigned to it. Under either narrow mode it also sees the tasks it holds a claim on and the tasks it created. An agent's mode and its token's both apply.": "„Според правата“ вижда всичко, което правата и таваните позволяват. „Само за поемане“ вижда само задачите, които могат да бъдат поети в момента, а „само възложените“ само задачите, възложени на него. И при двата тесни режима се виждат и задачите, които е поел, и тези, които е създал. Режимът на агента и този на токена важат едновременно.",
	})
}
