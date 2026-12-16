# Profile pictures for people and agents

## Why

Every person and agent is drawn as a generated monogram: two letters on the accent colour. In a
tenant with a handful of agents named alike ("Atlas build", "Atlas deploy") and people sharing
initials, the monograms read the same at a glance. People expect to put a face, and an agent's
owner a logo, on the name.

## What Changes

- An actor (a person's standing in a tenant, or an agent) can carry one uploaded picture. It is
  stored in the tix store, tenant-scoped, beside the actor. No external object storage.
- An upload is a PNG, JPEG or WebP image of at most 1 MiB whose declared size is at most
  4096 pixels on each side. The declared size is read before the image is decoded. The image is
  decoded, cropped to its centre square, scaled to 128x128 and re-encoded as PNG. Only the
  re-encoded image is stored, so metadata (EXIF, location, comments) and anything appended to the
  file never reach the store. A JPEG's EXIF orientation is applied before it is dropped.
- A file whose bytes are not one of the three formats, whose name or declared type names a
  different format, or that carries data after the image's end is refused with a message naming
  the field.
- New service methods `SetActorAvatar`, `RemoveActorAvatar` and `GetActorAvatar`. A person sets
  and removes their own picture; whoever holds `user:admin` sets and removes anyone's in the
  tenant, agents included. Any signed-in member of the tenant reads a picture, as they read the
  directory; an actor of another tenant is not found.
- HTTP `PUT`, `DELETE` and `GET /api/v1/actors/{id}/avatar`, with `~` meaning the caller. The
  picture is served as `image/png` with a strong ETag, `X-Content-Type-Options: nosniff`, a
  sandboxing content security policy and 304 on a matching `If-None-Match`.
- `Actor` and `User` objects carry `avatar_image`, the picture's digest, when one is set.
- CLI `tix account avatar set FILE` and `tix account avatar rm`, each with `--actor REF` for an
  admin, and `tix actor avatar REF` to save one.
- Web: a Picture section on Settings, Profile and on the actor screen when the reader may change
  it; the picture drawn instead of the monogram on the account menu, the user administration
  rows, the directory, the actor screen, comment bylines and the task's assignee. Every drawn
  picture has the person's name as its alt text and the monogram's size and shape.
- Audit entries `actor.avatar_set` and `actor.avatar_remove`, and an `actor.updated` event.
- One migration adds `actors.avatar_image` and the `actor_avatars` table.

## Capabilities

### Modified Capabilities

- `data-model`, `storage-engines`: the picture and where it is stored.
- `auth`: who may change and read a picture.
- `http-api`, `cli`, `web-ui`, `capability`: the surfaces.
- `audit-log`: the entries a change writes.

## Impact

- New dependency `golang.org/x/image` for the WebP decoder and a high quality scaler. It is the Go
  project's own module, pure Go, and keeps builds `CGO_ENABLED=0`.
- New package `internal/avatar` holds the decode, check and re-encode.
- `core.Actor` and `core.User` gain `AvatarImage`; new `core.AvatarFile` and `core.AvatarImage`.
- The terminal interface is exempt: it draws no image.
