# Design

## Where the project check lives

`lookupProject` resolves every project reference a caller hands the service. It now treats a
project other than the caller's pin as missing, so each of the twenty-odd call sites answers alike
without its own conversion, and the answer is the store's own not-found message. Internal callers
acting as the system actor are never pinned, so they are unaffected.

## Hidden parents in a root listing

Two readings were possible: leave such a task out, or count it as a root. Leaving it out hides a
task the reader may read from every listing that walks the hierarchy, and the gap itself says a
hidden parent exists. Counting it as a root matches what the reader already sees on the task,
an empty `parent_id`, so it is the one chosen.

The filter carries the projects whose parents count (`RootWithin`, set by the service from the
pin, never from the wire). When it is set, `root_only` matches a task with no parent or with a
parent outside those projects. Both engines build the same predicate.
