# Filtering

One expression language. What you type into the terminal interface's filter bar is what
`tix task ls --filter` takes, because both go through the same parser, and the HTTP API carries the same terms as
query parameters. A filter that selects a set of tasks in one place selects the same set in the others.

The browser's filter box once ran a second parser of its own. The two disagreed quietly: when the language
gained negation and weak matching, `-tag:ops` failed there with a clear error, which is survivable, but
`title~api` was swallowed as free text and matched nothing, which is an empty board, no error, and a reader
who reasonably concludes their tasks are gone. The browser bar, the terminal interface's bar and
`tix task ls --filter` now run the same parser and cannot drift again.

## The shape of an expression

Space-separated terms, combined with AND. A term is `key:value`, and a bare word is free text.

```sh
tix task ls --filter 'project:infra status:todo priority:high'
```

Quote a value that holds spaces. A quote that *opens* the token makes the whole thing free text instead, which
is how you search for a literal colon:

```sh
tix task ls --filter 'title:"rotate the API keys"'     # a term, with a multi-word value
tix task ls --filter '"status:todo"'                   # free text, matching the characters "status:todo"
```

## Negation: a leading `-`

Prefix the whole term with `-` to exclude instead of select.

```sh
tix task ls --filter '-tag:ops'                        # everything that is not tagged ops
tix task ls --filter 'status:todo -tag:chore'          # to do, excluding chores
tix task ls --filter '-assignee:01M3... -priority:low' # not theirs, not low priority
```

Negatable: `project`, `status`, `tag`, `assignee`, `creator`, `claimed-by`, `priority`, `level`, `is:`, `snoozed`
(except `snoozed:any`), `title`, `body`, `text`, and a bare word.

Not negatable: `sort`, `limit`, `parent`, `due`, `due-before`, `due-after`. Those name a shape of the listing rather
than a set of tasks, so "not sorted by title" is not a question with an answer; asking is a usage error, not a
silently ignored term.

Rules worth knowing:

- **An exclusion beats an inclusion of the same value.** `tag:ops -tag:ops` returns nothing. The terms are
  ANDed, and tix does not guess at what you meant.
- **A missing value is not an excluded value.** `-assignee:alice` returns unassigned tasks. Not being assigned
  to Alice is not the same as being assigned to somebody else, and SQL's `NOT IN` would have dropped them.
- **`-is:` inverts the sense.** `-is:claimed` means the same as `is:unclaimed`, and `-is:recurring` lists
  the tasks that carry no repeat rule.

### Why `-tag:ops` and not `tag:!ops`

The negation belongs to the term, not to the value. `status:!done` would put a sigil inside a value that could
legitimately start with `!`, and it gives no spelling at all for negating a bare word. A `NOT` keyword would
need operator precedence and parentheses, which this flat conjunction deliberately does not have. A leading `-`
is one character, applies uniformly to every negatable term, and is what people already type into search boxes.

## Weak matching: `~` in place of `:`

`:` is exact, `~` is weak. A weak match succeeds when the value appears anywhere inside the field; an exact
match succeeds only when the value is the whole field. Both ignore case.

```sh
tix task ls --filter 'title~api'                # any title containing "api", anywhere
tix task ls --filter 'title:"deploy the api"'   # only that exact title
tix task ls --filter 'body~rollback'            # the body
tix task ls --filter 'text~gateway'             # either field
tix task ls --filter '-title~wip'               # every title that does not contain "wip"
tix task ls --filter '-spam'                    # a negated bare word is a negated weak match
```

`~` applies only to `title`, `body` and `text`. `status~todo` is a usage error: a status is a value from a
fixed set, and a substring of one is not a meaningful question.

Wildcard characters in the value are literal. `title~100%` finds the task whose title contains `100%`, and does
not match `1000 things`.

## Weak match and the storage engine

**A weak match behaves identically on SQLite and on PostgreSQL.** It is a case-insensitive substring test
(`fold(col) LIKE fold(?)`) built once and run on both, and a shared conformance corpus is asserted against both
engines in CI. That is why it is a term of its own and not part of the free-text query.

Case folds beyond ASCII on both engines, so `title~ИМЕЙЛИ` finds `Имейли за поемане` and `title~äpfel` finds
`ÄPFEL`. SQLite's own `LOWER` and `LIKE` fold ASCII alone, so tix folds through a Unicode lower-casing function
of its own there; PostgreSQL uses `LOWER`, which folds by the database's locale (a database created with the
`C` locale folds ASCII alone). The same fold applies to free text on SQLite and to the activity screen's search.

**Free text is different, and always has been.** A bare word, or `text:value`, feeds each engine's *native*
search: a `tsvector` match on PostgreSQL, which is word-based and stemmed, and a `LIKE` on SQLite, which is a
substring. `tix task ls --query deploy` therefore matches `deployment` on SQLite and (depending on the
dictionary) may not on PostgreSQL. The divergence is kept because the native search
is what makes a large PostgreSQL install fast. If you need an answer that does not depend on the engine, use
`text~deploy` rather than a bare `deploy`.

## Every term

| Term | Meaning | Negatable | Weak |
| --- | --- | --- | --- |
| `project:KEY`, `p:KEY` | project key or id, in any case | yes | no |
| `status:NAME`, `s:NAME` | workflow state, in any case | yes | no |
| `tag:NAME` | carries the tag | yes | no |
| `assignee:REF`, `a:REF` | assigned actor, by handle or id, or `me` | yes | no |
| `@HANDLE` | the same as `assignee:HANDLE`, the way quick add writes it; `"@raj"` in quotes is free text | yes (`-@raj`) | no |
| `creator:REF` | who created it, by handle or id, or `me` | yes | no |
| `claimed-by:REF` | who holds the lease, by handle or id, or `me` | yes | no |
| `priority:NAME` | `highest`…`lowest`, or 1 to 5 | yes | no |
| `level:NAME` | access level: `public`, `internal`, `confidential` or `restricted`; ignored while the tenant has [access levels](access-levels.md) off | yes | no |
| `title:VALUE` | whole title | yes | `title~` |
| `body:VALUE` | whole body | yes | `body~` |
| `text:VALUE`, `q:VALUE` | title or body | yes | `text~` |
| `due:WINDOW` | `overdue` (or `late`), `today`, `week`, `month` | no | no |
| `due:<DATE`, `due:>DATE` | the same bounds, spelled with the comparison | no | no |
| `due-before:DATE`, `due-after:DATE` | due bounds | no | no |
| `parent:REF`, `parent:none` | subtasks of, or roots | no | no |
| `is:claimed`, `is:unclaimed`, `is:waiting-on` (alias `is:blocked`), `is:unblocked`, `is:recurring`, `is:root` | state predicates; `is:waiting-on` is a task waiting on an unfinished dependency, not one in a blocked workflow state | yes (except `is:root`) | no |
| `is:deleted` | also list soft-deleted tasks, alongside the rest; it widens, it does not narrow | yes | no |
| `is:trashed` | only soft-deleted tasks, the trash; `-is:trashed` is live tasks only | yes | no |
| `is:starred`, `is:unstarred`, `starred:true`, `starred:false` | tasks you starred, or did not | yes | no |
| `has:checklist` | the description carries a checklist | yes | no |
| `checklist:open`, `checklist:done` | a checklist item is still open, or every item is ticked | `checklist:open` only | no |
| `is:snoozed`, `snoozed:true` | only snoozed tasks; it narrows | yes | no |
| `is:awake`, `snoozed:false` | only tasks that are not snoozed, which is the default | yes | no |
| `snoozed:any` | snoozed tasks beside the rest; it widens, like `is:deleted` | no | no |
| `sort:FIELD`, `limit:N` | listing shape | no | no |
| bare word | free text, engine-native | yes (becomes a weak match) | n/a |

Dates take `YYYY-MM-DD`, `YYYY-MM-DD HH:MM`, or RFC 3339.

`is:deleted` is the expression spelling of `tix task ls --include-deleted`: the listing keeps its live
tasks and gains the soft-deleted ones, which carry `deleted_at`. A restored task is live again, so it stays
in the listing. `-is:deleted` is what every listing does already.

`is:trashed` is the narrowing one: only the soft-deleted tasks, which is the trash `tix task restore`
takes from. `tix task ls --trashed` says the same, `trashed=true` over the HTTP API, and the browser's
Trash entry in the sidebar is the task list filtered by it. `-is:trashed` (`trashed=false`) is live tasks
only.

When an `is:trashed` term is present it decides, whatever `is:deleted` says:

| Expression | Listed |
| --- | --- |
| nothing, or `-is:deleted` | live tasks |
| `is:deleted` | live and deleted |
| `is:trashed`, or `is:trashed is:deleted` | deleted only |
| `-is:trashed`, or `is:deleted -is:trashed` | live only |

## Stars

A star is personal: `is:starred` selects the tasks *you* starred, never anybody else's, and `-is:starred`
(or `is:unstarred`) the rest. There is no way to name another reader's stars, because the filter
names no reader; the service fills that in from whoever is asking.

Every listing already puts your starred tasks first, under every sort and in either direction, so the
term is for narrowing rather than ordering. On the command line `--starred` and `--starred=false` say the
same thing, and over the HTTP API `starred=true` and `starred=false`.

## Checklists

`has:checklist` selects tasks whose description carries a checklist item, ticked or not, and
`-has:checklist` the rest. `checklist:open` selects those with an item still to tick, and `checklist:done`
those that have items and none left open; `-checklist:open` keeps every task with nothing open, which
includes the ones with no checklist at all.

These terms read the text for a bullet (`-`, `*` or `+`), a space, `[ ]` or a ticked box, and a space, which is
what both storage engines can answer the same way and the terminal can answer in memory. The count on a
card is taken from the rendered Markdown instead, so a marker typed inside a code block, or an ordered
list item such as `1. [ ] ...`, is the one place the two can disagree: the filter counts the first and
not the second, the card the other way round.

## Snoozed tasks

A snoozed task is left out of every listing that does not ask for it, for every reader: a snooze is
set on the task, not by the person looking. It is snoozed while its `snoozed_until` is after the
moment the listing is answered, so it comes back on time whether or not a server is running.

| Expression | Flag | HTTP | Lists |
| --- | --- | --- | --- |
| nothing | nothing | nothing | tasks that are not snoozed |
| `is:snoozed`, `snoozed:true` | `--snoozed` | `snoozed=true` | only snoozed tasks |
| `-is:snoozed`, `is:awake`, `snoozed:false` | `--snoozed=false` | `snoozed=false` | tasks that are not snoozed |
| `snoozed:any` | `--include-snoozed` | `snoozed=any` | both |

The two families differ on purpose. `is:deleted` widens, because nobody goes looking for only the
deleted tasks by that name; `is:snoozed` narrows, because "what did I park" is exactly the question
people ask about snoozes. The widening spelling for snoozes is therefore `snoozed:any`, and
`-snoozed:any` is a usage error rather than a guess.

Reading one task by reference (`tix task show`, the task screen) always works on a snoozed task. Export,
copy and project deletion walk every task, snoozed or not.

## Deadlines

`due:` is the term for the question people actually ask. The named windows are relative to the moment the
filter is answered, so `due:overdue` means "the deadline has passed" wherever it is typed:

```sh
tix task ls --overdue                            # the shorthand, on the command line
tix task ls --filter 'due:overdue -status:done'  # the same bound, in the expression
tix task ls --filter 'due:week'                  # falling due in the next seven days
tix task ls --filter 'due:>2026-01-01 due:<2026-02-01'   # a bounded window
tix task ls --due-after 2026-01-01               # one end of it, as a flag
```

`due:<DATE` and `due:>DATE` are `due-before:` and `due-after:` under a shorter name; the older spellings
still work and mean exactly the same thing. Both bounds are inclusive, and both drop a task carrying no
deadline at all, because a task with no deadline does not fall inside one.

`--overdue`, `--due-before` and `--due-after` are the flag forms on `tix task ls`. A flag wins over the same
bound named in an expression, the way `--limit` and `--sort` already do, and `--overdue` beside an explicit
`--due-before` is refused rather than silently overriding it. The browser's deadline control and the
terminal's filter bar write the same `due:` term rather than a bound of their own, so the four surfaces
cannot drift.

A custom field is `field.NAME:VALUE`, which the whole expression language carries, so `--filter
'field.severity:sev1'` works on the command line as well as over HTTP. The value is read as JSON when
it parses as one, so `field.count:3` filters on the number and `field.paged:true` on the boolean,
falling back to the literal text. A custom field term cannot be negated or weakly matched yet, and
asking is a usage error rather than a term quietly dropped. See
[workflows.md](workflows.md#what-a-custom-field-filter-costs) for what one costs.

## A term that names nothing

A filter term naming something this tenant does not have fails the listing as `not_found`, exit 3. It
used to return an empty page and exit 0, which is the one answer that cannot be told apart from a
correct one: `tix task ls -p nosuchproject` printing `[]` reads as "that project has no work" rather
than "there is no such project", and a person, or an agent, acts on it.

```console
$ tix task ls -p nosuchproject
error: not_found: no project with key or id "nosuchproject"

$ tix task ls --status nosuchstatus
error: not_found: no workflow of this tenant defines a status "nosuchstatus"; the defined statuses are blocked, cancelled, doing, done, todo
```

This applies to `project`, `status`, `parent`, `assignee`, `creator` and `claimed-by`, on the
inclusion side and the exclusion side alike, and to the flags that carry the same terms. A `priority`
outside the range was already a usage error and needs no lookup.

**`me`.** In `assignee:`, `creator:` and `claimed-by:`, `me` is whoever is reading: `assignee:me`
is your own work, `claimed-by:me` what you hold, `-creator:me` what somebody else filed. It is
resolved by the service for the caller, so it means the same thing in the browser, the terminal, the
command line (`tix task ls --mine` is `assignee:me`) and the API, and a saved or shared filter holding
it lists each reader's own tasks.

**Saved filters.** A filter worth keeping can be saved under a name, with its sort and view: from the
browser's filter bar, from the terminal's palette, or with `tix filter save NAME --filter EXPR`.
`tix task ls --saved NAME` starts from one, and the flags beside it narrow it further. The expression
is checked when it is saved; the names in it are resolved each time it is used, like a typed one.

**Old keys.** A project that was given a new key keeps its old one as an alias, so `project:infra` goes
on selecting the tasks of the project now keyed `ops`. See [workflows.md](workflows.md#changing-a-projects-key).

**Case.** A project key and a status are matched without regard to case, because the store matches
both exactly, and `-p INFRA` or `--status TODO` selecting nothing is the same silent empty answer by
another route.

**Handles.** An actor reference is classified by shape: a value of exactly the length and alphabet of
a generated identifier is an identifier and is passed through without a lookup, so an actor of
another tenant stays assignable and filterable. Everything else is a handle, resolved against this
tenant's directory. Each distinct reference is resolved once per listing, and one cache is shared
between the inclusion and exclusion lists, so the cost is proportional to the references the filter
names rather than to the rows it returns.

**A status is checked against the tenant, not the listing.** The vocabulary is the union of the
states of every workflow the tenant defines. Workflows need not agree, so a status valid in one
project may be undefined in another, and checking a term against only the workflow of the project in
scope would refuse a query somebody legitimately meant: a listing spanning several projects, or the
whole tenant, may reasonably name a status only one workflow defines and should answer with that
workflow's tasks. A status some workflow declares is a real thing this listing may simply not reach,
and an empty page there is the truthful answer. A status no workflow declares can describe no task
anywhere and is a typo.

**A tag is the deliberate exception**, and it is recorded here so nobody later tidies it away. A tag
is free-form and comes into being by being applied, so there is no declaration against which one
could be called unknown: the only evidence a tag exists is that some task carries it, which makes "no
such tag" and "a tag with no tasks" the same state. Refusing the first would refuse the second, so
removing the last task from a tag would turn a working filter into a failure, a filter written before
the tag is first applied would fail rather than wait, and `-tag:ops`, whose whole purpose is that the
result carries none of it, would fail for naming a tag that is absent. `tix task ls -l nosuchtag`
returns an empty page and exit 0.

**A custom field key is the one remaining member of this family that still answers empty.** `--filter
'field.nosuchfield:high'` returns `[]` with exit 0 today. A field key is declared, unlike a tag, so
this is a gap, not a decision.

**A failed listing writes no document.** The error is the whole of the answer, so standard output
stays empty rather than carrying `[]` beside an error on standard error, which a pipeline reading
only stdout would read as a valid empty answer. Where records were already streamed before the
failure, a bracketed format is left unterminated on purpose, so a consumer parsing stdout gets a
syntax error rather than a short listing it would believe; NDJSON and YAML have no terminator to
withhold, and the lines already written stand, each true on its own.

In the browser, the same refusals are reported on the filter bar with the expression still in the
box, rather than replacing the listing with an error page. See
[web-ui.md](web-ui.md#the-task-list).

## Flags still work

`--filter` adds to the other flags rather than replacing them, so an alias carrying a house filter still
composes:

```sh
alias mine="tix task ls --filter '-tag:archived is:unblocked'"
mine --status todo --tag ops
```

## Over the HTTP API

Negated terms are `not_`-prefixed repeatable parameters; text terms are a repeatable `text` parameter carrying
the term in the same spelling the expression uses.

```console
$ curl -s -H "Authorization: Bearer $TIX_TOKEN" \
    'https://tix.example.com/api/v1/tasks?status=todo&not_tag=ops&text=title~api&text=-body~legacy'
```

| Parameter | Meaning |
| --- | --- |
| `not_project`, `not_status`, `not_tag`, `not_assignee`, `not_creator`, `not_claimed_by` | repeatable exclusions |
| `not_priority` | repeatable, numeric 1 to 5 |
| `level`, `not_level` | repeatable access level names |
| `starred` | `true` or `false`, against the caller's own stars |
| `checklist`, `checklist_open` | `true` or `false`; `has:checklist` and `checklist:open` |
| `snoozed` | `true`, `false` or `any`; absent leaves snoozed tasks out |
| `text` | repeatable; `title~api`, `body:exact`, `any~value`, each optionally `-` prefixed |

Everything is keyset-paginated as usual: there is no `OFFSET`, and the `cursor` a page returns is what fetches
the next one. See [api.md](api.md).

## Filtering activity

The activity feed is a different set of rows, so it takes a different set of terms: an audit entry has a kind
and a source, and no status, tag or due date to ask about. The spelling is shared (the same quoting, the same
leading `-` for negation), so only the vocabulary changes.

| Term | Meaning |
| --- | --- |
| `actor:WHO` | who made the change: an actor ID, a handle (`@ada` or `ada`), or `me` |
| `kind:TYPE` | what kind of record it happened to; `tix audit facets` lists every kind with its label |
| `action:NAME`, `type:NAME` | the recorded action, such as `task.update`; a trailing `*` matches a prefix, so `action:task.*` is every task action |
| `project:KEY` | entries about records in a project, by key or ID; a task's comments and artifacts count |
| `task:REF` | everything about one task: its own entries and those of its comments and artifacts |
| `since:WHEN`, `until:WHEN` | a time window: an age (`30m`, `12h`, `7d`, `2w`), a date (`2026-01-31`, read in UTC) or an RFC 3339 time; `until:` includes the minute or day it names |
| `source:NAME` | the surface it arrived through: `cli`, `web`, `api`, `tui`, `system` |
| `via:CHANNEL` | the access channel: `web`, `api`, `cli-local`, `cli-remote`, `ssh`, `mcp`, `sync`, `import`, `scim`, `caldav`, `system`, `unknown` |
| `token:NAME` | the API token the change was made with, by name |
| `text:VALUE`, `q:VALUE`, bare word | free text over the action, the kind, the source and the before and after snapshots; a word also matches an actor whose handle or name holds it, and a task reference matches that task's entries |

Every term except `since:` and `until:` negates with a leading `-`, including `-project:`, `-task:`,
`-action:task.*` and a bare `-word`. Values of one term are alternatives, different terms are
conjunctions, and every free-text word must match. A kind, channel or surface nothing records is refused
with the list that would work, and a project, task or handle that names nothing is refused as not found
rather than quietly matching no rows.

```sh
tix audit ls --filter "kind:task source:web -action:task.delete"
tix audit ls --filter "task:infra-5 since:7d" -o ndjson
tix audit ls --filter "project:infra -actor:me action:task.*"
tix audit ls --filter "via:ssh via:mcp -token:ci-agent"
```

The server answers the whole expression in one query, so every surface filters the same way: the CLI sends
`--filter` as it was typed, the API takes it as `filter=` on `GET /api/v1/audit`, and the browser's Activity
screen carries it in its link. `--filter` and the `tix audit ls` flags both apply, so a filter never widens
what `--subject-type`, `--project`, `--actor` or `--since` selected. See [audit-log.md](audit-log.md) for
the parameters and for `GET /api/v1/audit/facets`, which lists the values worth offering in a picker.
The Activity screen draws the expression as pills and builds it from an Add filter menu, quick presets and
a time control; [web-ui.md](web-ui.md#activity) describes them.

In the terminal interface, `v` opens the activity view and `/` filters it with the same expression, `C` clears
it. One term is missing there: an event carries no source, because the event log records what happened rather
than which surface asked for it, so `source:` is refused on the live tail by name and belongs to
`tix audit ls`, as are `project:`, `task:`, `since:` and `until:`, which ask about the stored log.
`via:` and `token:` work on the tail, because every event carries its channel and token name; see
[audit-log.md](audit-log.md).

## Related

- [scripting.md](scripting.md) for NDJSON output and piping listings
- [workflows.md](workflows.md) for custom fields and what filtering on one costs
- [api.md](api.md) for the rest of the query parameters
