# Fold case beyond ASCII in text search on SQLite

## Why

A Bulgarian task titled `Имейли за поемане` was found by `tix task ls --query Имейли` and by nothing in
another case: `--query имейли` and `--query ПОЕМАНЕ` returned no tasks, and neither did `title~`, `body~`
and `text~` terms, the web search box or the Ctrl-K palette. SQLite's builtin `LOWER` and `LIKE` fold ASCII
alone, so on a SQLite store text search was case-sensitive for every non-ASCII letter. The terminal's
in-memory matcher already folded with `strings.ToLower`, so it disagreed with the store as well.

## What Changes

- The SQLite store registers a deterministic SQL function, `tix_fold`, that lower-cases text by Unicode
  rules. The builtin `lower` is left alone, since an index expression may use it.
- The shared builder gains `Fold` and `FoldedLike`: `LOWER` on PostgreSQL, `tix_fold` on SQLite. Weak and
  exact text terms, the audit listing's free text and SQLite's free-text query fold through them.
- PostgreSQL behaviour is unchanged.

## Capabilities

### Modified Capabilities

- `task-management`: text matching ignores case for every letter, not only ASCII.

## Impact

`internal/store/sql/text.go`, `internal/store/sqlite/fold.go`, `internal/store/sqlite/task.go`,
`internal/store/sqltest`, `docs/filtering.md`.
