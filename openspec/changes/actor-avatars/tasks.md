# Tasks

## 1. Spec

- [x] 1.1 Proposal, design and delta specs; `openspec validate actor-avatars --strict` passes

## 2. Storage

- [ ] 2.1 Migration adding `actors.avatar_image` and the `actor_avatars` table (both engines)
- [ ] 2.2 `PutActorAvatar`, `GetActorAvatar`, `DeleteActorAvatar` and the digest on actor rows, SQLite and PostgreSQL

## 3. Contract, pipeline and service

- [ ] 3.1 `core.AvatarFile`, `core.AvatarImage`, `Actor.AvatarImage`, `User.AvatarImage` and the limits
- [ ] 3.2 `internal/avatar`: format, name and type agreement, trailing data, declared dimensions, decode, orientation, crop, scale, PNG
- [ ] 3.3 `avatar.self` authorization action
- [ ] 3.4 `SetActorAvatar`, `RemoveActorAvatar`, `GetActorAvatar` with audit entries and the event

## 4. Surfaces

- [ ] 4.1 Registry entries `actor.avatar.set`, `actor.avatar.remove`, `actor.avatar`, terminal exempted
- [ ] 4.2 HTTP routes, their body limit, client methods, regenerated OpenAPI
- [ ] 4.3 CLI `tix account avatar set|rm`, `tix actor avatar`
- [ ] 4.4 Web: Picture rows on Settings and the actor screen, the picture route, the picture in place of the monogram
- [ ] 4.5 Strings in every catalog

## 5. Docs and tests

- [ ] 5.1 Docs for the API, CLI, web UI, terminal and the skill
- [ ] 5.2 Pipeline, store (both engines), migration, service, HTTP, CLI and web tests
