# Design

## One source per reader

The view draws the stored log when the session may call `ListAudit`, and the session's event tail
otherwise. Mixing events and entries in one list would put two sequence spaces and two vocabularies
(`task.claimed` against `task.claim`) side by side, so the log view never draws an event: an event is only
a reason to read the newest page again. The page is merged by audit sequence; a page with nothing in
common with what is held replaces it, since more was written than one page carries.

## Which events trigger a read

Only what an event carries without a lookup is checked before reading: the subject kind, the channel, the
token name, and the project when the filter names a key this session has listed. Actors (handles, `me`),
task references and free text are the server's to resolve, so an event that passes reads the log rather
than being matched by a guess. One read is in flight at a time; events during it mark it stale and it is
repeated once when it lands. Each read carries the generation of the filter it was made for, and a page
for an older filter is dropped.

## Paging

Entries are held oldest first and read newest first with `Sort: seq, Direction: desc`, a hundred at a
time. The cursor the service returns with the newest page reads the page before it, so reaching the top
row prepends that page and moves the selection by its length to stay on the same entry.

## Completion

The bubbles text input already matches whole-value suggestions and accepts them with `tab`, so the filter
bar feeds it every expression that completes the last word: a key while the word has no colon, then the
key's values. The vocabulary is the static one in `core` (kinds, actions with their `kind.*` prefixes,
channels, surfaces) plus the projects the session has listed and the actors and tokens `AuditFacets`
returns, read once per session. The candidates are listed under the field because the inline completion
only shows one.
