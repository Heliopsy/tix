# Design

## One expression, every control a link

The expression is the state. The box submits it; every pill, preset, menu option and time preset is a
link to `/activity?filter=` with one term added, removed or flipped; the From and To form submits the
rest of the expression as a hidden field. Nothing needs JavaScript, and the address is always the
screen. `activityQuery.with` replaces a term selecting the same thing (so adding `-kind:task` drops
`kind:task`, and a new `since:` moves the bound), and `toggled` drives presets and menu options.

## Old parameters

They are folded into the expression on read, in a fixed order, rather than redirected, so every existing
link and test keeps answering 200 and the live fragment accepts them too. From and To are read in the
reader's zone and written as RFC 3339 instants, To as the last nanosecond of its minute or day, because
a bare date in the grammar is read in UTC. The page carries the canonical address and
`activityfilter.js` replaces the old one with it. Actors named by ID are written back by handle.

## Popovers, not a framework

Add filter and the time control are `popover` elements opened by `popovertarget`, like the task screen's
Filters menu. The script adds listbox roles, a search over every option, arrow keys and the exclude
modifier only after it loads, so the markup without it is plain lists of links. Pure decisions (word
splitting, exclusion, matching, key handling) live in `decide.js` with node tests.

## Refusals

A filter the service refuses as invalid or not found renders the screen with that status. The term at
fault is found by parsing each term alone, then, only on this path, by asking the service about each term
alone with a page of one.

## Folded runs

A busy minute (25 tokens made in a row, a task's fields and comments worked through) used to fill the
page. The web groups a page into rows first (multi-hop moves, as before), then folds back-to-back rows
into runs: same actor, same day, and either the same task or the same action on the same kind of record.
The rule and the counted sentence live in `internal/activity` (`Page.SameRun`, `Page.RunSentence`) so the
API's display block and the TUI can fold the same way; this change wires the web only. A run is folded
within one page of the feed, so it may continue on the next page. The entries are a `<details>` under the
sentence, which needs no script; the expander guard allows it as a detail of its row.

## Row tools

Raw and Copy JSON are hidden until the row has the pointer or keyboard focus on a fine pointer, and always
shown on touch. A per-row popover menu was tried first and dropped: Raw's dialog returns focus to Raw when it
closes, and Raw inside a closed menu cannot take it. The action badge is drawn only when `activity.Worded`
says the sentence cannot say the action ("Sync run"), labelled by `core.AuditActionLabel` instead of the old
verb class, so sync rows no longer read "other".

## Deferred

Action labels come from `core.AuditActionLabel` and are not translated; the menu shows the action code
beside them.
