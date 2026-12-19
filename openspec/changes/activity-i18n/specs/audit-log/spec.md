## ADDED Requirements

### Requirement: Readable audit words follow the reader's language

The sentences, subject labels, folded-run sentences, kind labels, nouns and action labels the service
words SHALL be in the reader's language for every language tix ships, falling back to English. Recorded
values, the verb token and action names SHALL NOT change with the language.

#### Scenario: A Bulgarian reader

- **WHEN** a reader whose language is Bulgarian lists the log with readable rows
- **THEN** each summary and kind label is in Bulgarian
- **AND** each entry's verb and action are the recorded English tokens

### Requirement: The API honours Accept-Language for audit words

`GET /api/v1/audit` with `display=true` and `GET /api/v1/audit/facets` SHALL answer their readable words
in the language the request's `Accept-Language` asks for, and in English when it names no language tix
ships or is absent.

#### Scenario: A language tix does not ship

- **WHEN** a client asks for the facets with `Accept-Language: es, it;q=0.9`
- **THEN** the labels are in English

#### Scenario: Bulgarian facets

- **WHEN** a client asks for the facets with `Accept-Language: bg`
- **THEN** the kind and action labels are in Bulgarian and their values are unchanged
