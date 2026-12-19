## ADDED Requirements

### Requirement: The terminal Activity view folds runs of work

The terminal Activity view over the stored log SHALL read with `fold` and SHALL draw the entries the
server marks as one run as one row with the run's sentence and how many entries it holds ("3 entries"), as
the web words it. `enter` on that row SHALL draw each entry of the run under it, and `enter` on the row or
one of its entries SHALL fold them again. When the newest page is read again, entries already held SHALL
take the page's display, so a run that grew is counted as it is now.

#### Scenario: A run folds

- **WHEN** the log holds three updates of one task by one actor back to back
- **THEN** the view draws one row reading "updated REF 3 times" with "3 entries", and none of the three updates on its own line

#### Scenario: A run opens and folds

- **WHEN** the reader presses `enter` on a folded row, and again on one of its entries
- **THEN** the entries are drawn under the row, and then folded again with the row selected
