# Read Taskwarrior exports and todo.txt files

## Why

A Taskwarrior `task export` could not be imported without a mapping file. Its title lives in `description`,
which the suggestion maps to the task body for every other tool, so every row failed with "title is empty",
and its dates (`20270115T090000Z`, the only layout the Taskwarrior JSON format allows) did not parse.

A todo.txt file read with `--lines` went through quick-add syntax, where `@name` assigns the task. In
todo.txt `@phone` is a context, so most lines were refused as naming an unknown person, and `(A)`, `x`,
the dates and `+project` were left in the title or refused.

## What Changes

- A file whose tasks carry `uuid`, `description`, `status` and `entry` is recognised as a Taskwarrior
  export and read with a built-in mapping: description to title, annotations to the body, uuid to the
  external id, project and tags to tags, depends to dependencies, recur and until to the repeat rule,
  status and H/M/L priority by meaning.
- A Taskwarrior recurring template is skipped; its pending instance carries the repeat rule.
- Taskwarrior's basic ISO 8601 date layout is read wherever a date is.
- A new import format `todotxt`, also chosen for a file named `todo.txt` or `done.txt`, reads the todo.txt
  format. `@` keeps its meaning in quick-add syntax and in `--lines`.

## Capabilities

### Modified Capabilities

- `import-export`: the task import reads Taskwarrior exports and todo.txt files.

## Impact

`internal/taskio` (detection, suggestion, Taskwarrior shaping, todo.txt reader), `internal/service`
(the todotxt format), `internal/core` (the format and its detection by name), `cmd` (`--format todotxt`),
`internal/web` (a todo.txt upload goes straight to the preview), `api/openapi.yaml` (descriptions),
`docs/import-export.md`, `docs/migrating.md`.
