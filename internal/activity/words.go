// SPDX-License-Identifier: AGPL-3.0-or-later

package activity

import (
	"context"
	"fmt"
	"strings"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/i18n"
)

// Context is the catalog context of the words a sentence puts together from
// parts: nouns, plurals, field names and counts, which read differently on
// their own elsewhere in the interface.
const Context = "activity"

// word is one part of a sentence in lang: a noun, a plural, a field name.
func word(lang, text string) string { return i18n.C(lang, Context, text) }

// say formats one sentence shape in lang. The shape comes from the catalog,
// whose entries carry no markup (a test in internal/web holds them to their
// keys), so only the arguments need the caller's escaping.
func say(lang, key string, args ...any) string {
	text, _ := i18n.Lookup(lang, key)
	return fmt.Sprintf(text, args...)
}

// sentenceShapes are every shape Sentence formats.
var sentenceShapes = []string{
	"%s moved %s from %s to %s", "%s moved %s from %s to %s (%d steps)",
	"%s created %s", "%s deleted %s", "%s restored %s", "%s claimed %s", "%s changed %s",
	"%s released the claim on %s", "%s renewed the claim on %s", "%s reclaimed the lease on %s",
	"The claim on %s expired", "%s signed in", "%s signed out",
	"%s added %s to the tenant", "%s removed %s from the tenant",
	"%s updated %s", "%s updated %s on %s",
	"%s signed in %s", "%s signed out %s", "%s and %s", "%d times",
}

// subjectShapes name a record a reader can look up.
var subjectShapes = []string{
	"a comment on %s", "an artifact on %s",
	"the project %s", "the workflow %s", "the tenant %s", "the user %s",
}

// partWords are the words of a sentence that are not a shape: the system as
// an actor, a page's own subject, how often.
var partWords = []string{"The system", "this", "once", "twice", "a record", "records"}

// Keys are every catalog key the package asks for, contexts included, so the
// catalog tests can hold each shipped language to them.
func Keys() []string {
	out := append(append([]string(nil), sentenceShapes...), subjectShapes...)
	ctx := func(texts ...string) {
		for _, t := range texts {
			out = append(out, Context+i18n.Context+t)
		}
	}
	ctx(partWords...)
	for _, label := range fieldLabels {
		ctx(label)
	}
	for _, ph := range taskPhrases {
		out = append(out, ph.lead, ph.bare)
	}
	for _, ph := range extraPhrases {
		out = append(out, ph.lead, ph.bare)
	}
	for _, k := range core.AuditKinds() {
		ctx(k.Noun, englishPlural(k.Label))
		out = append(out, k.Label)
	}
	for _, a := range core.AuditActions() {
		out = append(out, a.Label)
	}
	for _, v := range core.ViaKinds {
		out = append(out, v.Label())
	}
	for _, s := range core.AuditSources {
		out = append(out, s.Label())
	}
	return out
}

// ActionLabel is an action's label in lang, for a picker or a badge.
func ActionLabel(lang, action string) string {
	return i18n.T(lang, core.AuditActionLabel(action))
}

// LocalizeFacets puts the labels and nouns of a facets answer in lang. Values
// stay as recorded; only the words a person reads change.
func LocalizeFacets(lang string, f *core.AuditFacets) {
	if f == nil {
		return
	}
	for i, k := range f.Kinds {
		f.Kinds[i].Label = i18n.T(lang, k.Label)
		f.Kinds[i].Noun = word(lang, k.Noun)
	}
	for i, a := range f.Actions {
		f.Actions[i].Label = i18n.T(lang, a.Label)
	}
	for i, c := range f.Vias {
		f.Vias[i].Label = i18n.T(lang, c.Label)
	}
	for i, c := range f.Sources {
		f.Sources[i].Label = i18n.T(lang, c.Label)
	}
}

// englishPlural names records of a kind in the middle of an English
// sentence: "API tokens", "sync sources". A label opening on an acronym
// keeps its capitals.
func englishPlural(label string) string {
	if len(label) > 1 && label[1] >= 'a' && label[1] <= 'z' {
		return strings.ToLower(label[:1]) + label[1:]
	}
	return label
}

// languageKey carries the reader's language through a context.
type languageKey struct{}

// WithLanguage returns ctx carrying lang, the language the API answers a
// request's readable words in.
func WithLanguage(ctx context.Context, lang string) context.Context {
	return context.WithValue(ctx, languageKey{}, lang)
}

// LanguageOf is the language ctx carries, English when it carries none.
func LanguageOf(ctx context.Context) string {
	if lang, ok := ctx.Value(languageKey{}).(string); ok && i18n.Supported(lang) {
		return lang
	}
	return i18n.English
}
