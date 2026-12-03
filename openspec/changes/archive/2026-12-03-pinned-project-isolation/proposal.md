# Keep a project-pinned token inside its project, and comments with their authors

## Why

A token pinned to one project was still able to reach other projects through a few paths that
authorized against no project at all: bundle export and import, statistics, a task's parent, the tag
list, and the lease sweep and snooze wake. A reference to another project's task was refused with a
forbidden naming the project, where a missing one was not found, which told the token the task existed.
Separately, any member could rewrite or delete anyone's comment, and the comment stayed attributed to
its author. Bundle import stored webhook endpoints without the checks registering one applies.

## What changes

- Bundle export and import authorize each project they read or write. A pinned token exports its own
  project only, applies a template only onto its own project, and cannot create a project.
- Statistics for a pinned token cover its project alone; naming another project is refused.
- A parent must be a task the caller may update, and a pinned token is told another project's task is
  not found, as for a reference that names nothing.
- The tag list for a pinned token holds the tags scoped to its project or carried by its tasks.
- Lease sweep and snooze wake for a pinned token touch only its project.
- Only a comment's author edits it; the author or an unpinned tenant admin deletes it. The web view
  offers the controls accordingly.
- A bundle's webhook endpoints are held to the URL, transport and event filter rules registration uses.
