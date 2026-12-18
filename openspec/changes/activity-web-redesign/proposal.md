# A filter bar for Activity that people can use

## Why

The Activity screen's filter was a row of eight loose controls: a text box, two dropdowns, a token box,
an action box, two always-open date and time inputs and a Filter button. It wrapped onto three lines,
could not exclude anything, could not narrow to a project or a task, showed chips that only removed, and
said nothing useful when a term was wrong beyond an error page. #451 moved the whole filter into one
server-side expression with negation, projects, tasks, time windows and facets; the screen still drew the
old controls on top of it.

## What Changes

- The bar is one expression box (`filter=`) with completion, an Add filter menu, a time control and
  quick presets. Every term in force is a pill: key, is / is not (a link that flips it), the value with
  the person's picture or the project's colour, and a remove link.
- Add filter lists Person (me first, then the log's actors with pictures), Project (with colours), Kind
  (grouped), Action (grouped by kind), Channel and Token. An option adds its term or takes it out, and a
  second link beside it excludes. With JavaScript a search narrows every section and the keyboard moves
  through what is left; Shift or Alt excludes. On a phone it opens as a bottom sheet.
- The time control offers the last hour, 24 hours, 7 and 30 days, any time and a From and To pair read in
  the reader's zone, written into the expression as `since:` and `until:`.
- Presets: Mine, People only (no system, sync or import), Today, This week, and the project the reader
  came from.
- A term the server refuses keeps the screen, with the reason under the box and the term marked. A filter
  matching nothing offers to drop its narrowest term.
- Rows show the actor's picture, the sentence, the verb, the project with its colour, the kind and the
  channel, each a link that adds its term (Shift or Alt excludes), under a heading per day.
- Task History gets All activity (`task:REF`), the project page Activity (`project:KEY`), and the actor
  screen's All activity uses `actor:@HANDLE`.
- The old parameters (`q`, `actor`, `kind`, `source`, `via`, `token`, `action`, `from`, `to`) still work,
  folded into the expression, and the address is replaced with the `filter=` one.

## Impact

- Affected specs: web-ui.
- No API, store or CLI change. tix-mobile mirrors the interaction model in its own change.
