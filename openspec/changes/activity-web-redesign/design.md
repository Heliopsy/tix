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

## Deferred

Action labels come from `core.AuditActionLabel` and are not translated; the menu shows the action code
beside them.
