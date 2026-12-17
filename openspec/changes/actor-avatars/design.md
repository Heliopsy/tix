# Design

## What carries the picture

The picture belongs to an actor, not to an account. An account spans tenants, but its name is
already per tenant (`UpdateUser` sets the actor's display name, and the account's only when the
person has no other tenant), and agents have no account at all. Keeping the picture on the actor
means one rule for people and agents, every read and write goes through the tenant-scoped
builder, and an administrator of one tenant can never change what another tenant shows.

A person in two tenants sets a picture in each. That is the cost, and it is the safe side: a
picture set in one tenant is not disclosed to the other.

## Storage

The digest goes on the actor row (`actors.avatar_image`, empty for none), so the directory,
`GetActor`, `WhoAmI` and the user listing carry it without a join and without reading bytes. The
bytes live in `actor_avatars`, a tenant-scoped table keyed by actor, deleted with the actor or the
tenant. This is exactly how `projects.icon_image` and `project_icons` work, and it is portable
SQL, so one migration serves SQLite and PostgreSQL. A put deletes then inserts, as the project
icon store does, because the two engines spell an upsert differently.

## The image pipeline

Lives in `internal/avatar`, called only by the service. `internal/core` cannot hold it because
the WebP decoder is not in the standard library.

1. Size: more than 1 MiB is refused before anything is parsed.
2. Format: the leading bytes decide (PNG signature, JPEG SOI, RIFF/WEBP). GIF, SVG, HTML and
   anything else are refused. When the upload names a file, its extension must be `.png`,
   `.jpg`, `.jpeg` or `.webp` and must name the format the bytes are; when it declares a content
   type other than `application/octet-stream`, that must agree too. A PNG called `photo.jpg` is
   refused: the name lying about the bytes is the shape of an upload trying to be read as
   something else.
3. Structure: the file is walked to its end marker (PNG `IEND`, JPEG `EOI` after the scans,
   the RIFF length for WebP) and refused when bytes follow it. That is where a polyglot keeps its
   second document. Phone "motion photos" append a video after the JPEG and are refused too; the
   person exports a still. Re-encoding would drop the trailer anyway; refusing it says so.
4. Dimensions: `DecodeConfig` reads the declared width and height from the header, and more than
   4096 on either side is refused before a full decode, so a small file declaring a huge canvas
   never allocates it.
5. Decode with the decoder for the detected format only, never `image.Decode`, so a format
   registered by some other import cannot be reached. At most two decodes run at once, so a burst
   of uploads cannot multiply the worst case memory (a 4096x4096 RGBA canvas is 64 MiB).
6. Orientation: a JPEG's EXIF orientation tag is read and applied, so a phone photo is upright
   after its metadata is dropped.
7. Crop to the centre square, scale to 128x128 with Catmull-Rom, encode as PNG. Transparency is
   kept. The output is always `image/png`, whatever came in.

128 pixels covers the largest place a picture is drawn (34 CSS pixels in the user list) at three
times density and a 40 dp mobile avatar at 3x, and a re-encoded photo stays near 40 KiB. PNG is
lossless and keeps a logo's transparency, and having one output type makes the served type a
constant.

The stored bytes are the re-encoded image and nothing else, so EXIF, GPS, comments, ICC
profiles and any appended payload are gone by construction rather than by a strip list.

## Who may do what

- Read (`GetActorAvatar`): any signed-in caller in the tenant, the same as `GetActor` and
  `ListActors`, since the directory already answers who is here. An identifier of another tenant
  is not found, exactly like a missing actor, so the route enumerates nothing outside the
  caller's tenant. A token reaches only its own tenant.
- Change own (`avatar.self`, needing `task:read`): every role, viewer included, sets and removes
  their own picture, as they manage their own calendar feed and app passwords. A token pinned to
  a project is refused, because the picture shows tenant-wide.
- Change anyone's: `user:admin`, the scope that already changes a person's name in the tenant.
  It reaches agents too, which is how an agent gets a picture. Changing a person whose role is
  above what the caller may grant is refused, as `UpdateUser` refuses it. The system actor has no
  row and cannot carry a picture.

## HTTP

`PUT /api/v1/actors/{id}/avatar` takes `AvatarFile` as JSON (`name`, `content_type`, `data` in
base64), like a project icon file, so MCP and every client already speak it. The route gets its
own body limit (the base64 size of 1 MiB plus room for the envelope) in place of the general
1 MiB one. `~` is the caller, as it is for a tenant.

`GET` answers with the PNG, `Cache-Control: private, no-cache`, a strong ETag of the digest,
`nosniff`, the icon's sandboxing content security policy, and 304 on a matching
`If-None-Match`. The browser route is the same with `?v=DIGEST` making it cacheable for good,
since a new picture is a new address.

## Contract

`Actor.avatar_image` and `User.avatar_image` carry the digest when a picture is set. A client
builds the address from the actor id; the digest is the cache key. The field name follows
`icon_image` on projects and tenants.

## Audit

`actor.avatar_set` and `actor.avatar_remove`, subject `actor`, with the actor's naming fields and
digest before and after (never the bytes), and an `actor.updated` event carrying the digest.
Removing a picture that is not there changes nothing and writes nothing.

## Where it is drawn

Instead of the monogram, same size and shape, with the actor's name as alt text: the account
menu button, the user administration rows, the directory rows, the actor screen heading, comment
bylines, and beside the task's assignee. The global admin screens list people of other tenants,
whose pictures belong to those tenants, so they keep the monogram. The task list rows keep the
handle as text: a picture on every row would cost a request per assignee on the busiest screen.
The terminal interface draws no image.

## Project grants and restricted projects

A picture belongs to an actor and says nothing about any project, so reading one needs only a session or token
of the tenant, the same as the directory, and a project hidden from the reader changes nothing about it. Project
grants neither block nor widen a picture change: your own needs the tenant-wide `task:read` behind
`avatar.self`, which is not project-confinable, so a token pinned to one project is still refused. Anybody
else's needs the tenant-wide `user:admin`, which no project role carries, so a project manager cannot change
a teammate's picture.
