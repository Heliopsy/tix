# Tasks

## Spec

- [x] Proposal, design and delta spec

## Web

- [x] Expression model: fold old parameters, with/without/toggle, canonical address, actors by handle
- [x] Filter bar: box with completion, pills, presets, Add filter menu, time control
- [x] Refused filter state with the term marked; no-match state offering the narrowest term
- [x] Rows: avatar, project colour, kind and channel links with terms, day headings
- [x] Entry points from task History, the project page and the actor screen
- [x] `activityfilter.js` with decisions in `decide.js` and node tests
- [x] Stylesheet part `830-activity-bar.css`, phone sheet and sideways scrolling pills
- [x] Bulgarian, German and French strings

- [x] Presets on only for their exact term; time presets replace one another
- [x] Fold runs of one actor's entries (`activity.Page.SameRun`, `RunSentence`) into a counted row with a details toggle
- [x] Overflow menu for Raw and Copy JSON; action badge only where the sentence cannot say it
- [x] Denser rows, long names clamped with an ellipsis and a title

## Docs and checks

- [x] docs/web-ui.md and docs/filtering.md
- [x] Screenshot states for the filtered feed, Add filter, the time control and Bulgarian
- [x] Screenshot states for the row menu, Raw through it, and a folded run
- [x] Web tests for pills, presets, menu, time, refusal, empty state, rows and entry points
