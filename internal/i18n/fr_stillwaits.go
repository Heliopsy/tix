// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

func init() {
	register(French, map[string]string{ // #nosec G101 -- interface text keyed by its English, not credentials
		"%s is %s but still waits on %s": "%s est %s mais attend encore %s",
	})
}
