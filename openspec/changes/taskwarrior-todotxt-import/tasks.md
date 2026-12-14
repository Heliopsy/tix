# Tasks

## 1. Taskwarrior

- [x] 1.1 Detect a Taskwarrior export by its required fields
- [x] 1.2 Built-in column mapping, annotations as a dated list, H/M/L priority, pending with start as active
- [x] 1.3 Skip recurring templates, keep the rule on the pending instance, translate recur and until
- [x] 1.4 Read the `YYYYMMDDTHHMMSSZ` date layout
- [x] 1.5 Tests: synthetic export read with no mapping, imported twice without duplicates

## 2. todo.txt

- [x] 2.1 `todotxt` import format, detected from the names todo.txt and done.txt
- [x] 2.2 Read completion, priority, dates, contexts, projects, due:, rec:, pri: and other key:value pairs
- [x] 2.3 `--format todotxt` on the command line; a todo.txt upload in the browser skips the column steps
- [x] 2.4 Tests: line rules from the format's own examples, a synthetic file through the service and the browser

## 3. Documentation

- [x] 3.1 `docs/import-export.md` mapping tables for both, `docs/migrating.md` pointer
