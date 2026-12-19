# Put Activity's words in the reader's language

## Why

The Activity screen's chrome was translated, but the rows were not: the sentences ("raj updated
INFRA-5 twice"), the folded-run sentences, the action badges and the action labels in the filter menu
were English for a reader browsing in Bulgarian, German or French. The API's `display=true` rows and
`GET /api/v1/audit/facets` had no way to ask for another language at all, so the mobile app showed
English sentences inside an otherwise translated screen.

Two smaller gaps came out of the same review: a project page on a phone had no way to its activity,
because the header line hides the link there, and every picture in the activity rows and filter pills
named the person in its alt text right beside their written name, so a screen reader said it twice.

## What Changes

- `internal/activity` words every sentence, subject label, run phrase and count through
  `internal/i18n`, in the language its page carries (`activity.WithLanguage`). Every shipped language
  (en, bg, de, fr) holds every word; `activity.Keys` lists them for the catalog tests.
- Action labels, the terminal interface's source label, kind nouns and plurals join the catalogs. The
  web feed translates badges, action pills and the action menu.
- `GET /api/v1/audit?display=true` and `GET /api/v1/audit/facets` answer their readable words in the
  language `Accept-Language` asks for, English when it names none tix ships. Values (`type`, `value`,
  `verb`, action names) never change. There was no precedent for a localised API answer, so this is it.
- A project page on a phone carries Activity as an icon among the project's actions; wider screens keep
  the link under the project's name.
- A picture drawn beside the name it shows has an empty alt and is hidden from assistive technology.

## Capabilities

### Modified Capabilities

- `audit-log`: readable audit words follow the reader's language.
- `web-ui`: project activity on a phone; decorative pictures beside names.

## Impact

`internal/activity`, `internal/i18n` (three new catalog files), `internal/httpapi` (the two audit
handlers), `internal/service` (facets), `internal/web` (activity feed, filter bar, avatar partial,
project header), `docs/audit-log.md`, `api/openapi.yaml` (descriptions only).
