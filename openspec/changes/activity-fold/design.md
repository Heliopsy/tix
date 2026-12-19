# Design

## Mark runs, keep the page flat

Two shapes were possible: return folded rows (a run head with its entries nested), or keep returning every
entry and mark each with the run it belongs to. Nesting changes what an item is, so every client that reads
`items` would have to learn it, and a page's `limit` would stop counting what comes back. Marking keeps the
page a page of entries: `limit` and the cursor mean what they meant, `display=true` clients see nothing
new, and a client that folds groups adjacent entries with the same `run.first_seq`.

Each entry of a run carries the same `run` object, the summary repeated. That costs some bytes on a run
and saves a client from finding a head before it can draw a member.

## Naming a run

`first_seq` is the run's oldest entry. New entries arrive at the newest end, so reading the newest page
again grows a run without renaming it, and a client can keep a run open across that read. `last_seq` is
there so a client can tell where it ends without counting.

## The page edge

A run cut by a page boundary would come back as two runs, each with its own count and sentence, and a
client that pages back would draw two rows for one burst. A folded page instead reads ahead once, up to
100 entries in the same order, and keeps those that continue the run its last entry is in; the cursor is
taken after the last kept entry. A run longer than that is cut and continues on the next page as a run of
its own, a bound on the extra read that a person reading the feed will not meet in practice. A page that
read ahead and found nothing more reports no cursor.

## The day

The web breaks a run at the reader's day heading. The service uses the caller's effective timezone from
their time settings, the zone their dates are shown in everywhere, and the server's local zone when none
is set. A terminal whose local configuration overrides the zone may draw a day heading in a different
place than the server broke the run; the run still reads correctly, it just may sit across midnight there.

## One owner

`activity.Page.Runs` splits entries with `SameRun` and the day check; `Page.Fold` words each run with
`RunSentence` in plain text and sets it on the displays. The web screen folds its own grouped rows
(transitions folded into one move first) and keeps its own loop over `SameRun`; it is not moved onto
`Fold` here because its rows are not entries.

## The terminal

The terminal already reads `ListAudit` with `display`; it now asks for `fold` and builds its rows from the
marks: a run is a row with `▸`, the run's sentence and `N entries`, open runs draw `▾` and each entry
indented under the row. Selection moves over rows. When the newest page is read again, entries already
held take the page's display, so a run that grew or formed out of a held entry is drawn as the server
words it now.
