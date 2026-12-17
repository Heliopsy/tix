# Tasks

## 1. Spec

- [x] 1.1 Proposal, design and delta specs; `openspec validate actor-avatars --strict` passes

## 2. Storage

- [x] 2.1 Migration adding `actors.avatar_image` and the `actor_avatars` table (both engines)
- [x] 2.2 `PutActorAvatar`, `GetActorAvatar`, `DeleteActorAvatar` and the digest on actor rows, SQLite and PostgreSQL

## 3. Contract, pipeline and service

- [x] 3.1 `core.AvatarFile`, `core.AvatarImage`, `Actor.AvatarImage`, `User.AvatarImage` and the limits
- [x] 3.2 `internal/avatar`: format, name and type agreement, trailing data, declared dimensions, decode, orientation, crop, scale, PNG
- [x] 3.3 `avatar.self` authorization action
- [x] 3.4 `SetActorAvatar`, `RemoveActorAvatar`, `GetActorAvatar` with audit entries and the event

## 4. Surfaces

- [x] 4.1 Registry entries `actor.avatar.set`, `actor.avatar.remove`, `actor.avatar`, terminal exempted
- [x] 4.2 HTTP routes, their body limit, client methods, regenerated OpenAPI
- [x] 4.3 CLI `tix account avatar set|rm`, `tix actor avatar`
- [x] 4.4 Web: Picture rows on Settings and the actor screen, the picture route, the picture in place of the monogram
- [x] 4.5 Strings in every catalog

## 5. Docs and tests

- [x] 5.1 Docs for the API, CLI, web UI, terminal and the skill
- [x] 5.2 Pipeline, store (both engines), migration, service, HTTP, CLI and web tests
