# Design

## Where the language comes from

The web already picks a language per request (`langOf`: the settings cookie, else Accept-Language). The
API had no localised output, so it takes the plain HTTP answer: `i18n.Negotiate(Accept-Language)`, English
when nothing matches. A query parameter was considered and left out; the header is what every HTTP client
and the mobile app's fetch layer already send.

The language travels in the context (`activity.WithLanguage` / `LanguageOf`) rather than as a parameter of
`ListAudit` and `AuditFacets`, so no `core.Service` signature changes, the remote client needs nothing, and
`activity.NewPage` picks it up wherever a page is built. A context without one reads English, which keeps
the CLI and TUI output as it was.

## Sentence shapes

Sentences are catalog shapes formatted with the pieces (`"%s moved %s from %s to %s"`), so a language can
reorder them with indexed verbs. The words that are not shapes (nouns, plurals, field labels, "once",
"this", "The system") use the `activity` context, since "a task" or "tasks" alone might read differently
elsewhere in the interface. Shapes carry no markup, which the catalog tests already enforce, so only the
pieces are escaped.

German runs use the Präteritum and French the passé composé so that "<actor> <phrase> <count>" and the
joined phrases stay grammatical without per-language code. A separable German verb with a count after
it ("stellte sie wieder her zweimal") is understandable but clumsy; fixing it would need a shape per
count, which is not worth it for the few verbs affected.

## Phone header

The project header line already hides its Activity link under 600px. The first try put an Activity icon
among the project's action buttons, but on a phone that row is full and the extra button wrapped it,
pushing the first task past the 310px layout budget the UI regression run holds. The icon now sits in the
heading line beside the name and the star, where it adds no line, and only under 600px, so a wider screen
shows the link once.
