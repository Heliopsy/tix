## Tasks

- [x] Service: authorize every project a bundle exports or imports into; refuse a pinned token other projects and new ones
- [x] Service: confine statistics, the tag list, lease sweep and snooze wake to a pinned token's project
- [x] Service: authorize a parent; answer not found for a task outside a token's pin
- [x] Policy and service: only the author edits a comment; the author or an unpinned tenant admin deletes it
- [x] Web: offer comment edit and delete only to who may use them
- [x] Service: validate imported webhook endpoints like registered ones
- [x] Store: `ListProjectTags` in both engines
- [x] Tests, each watched failing against the old code
- [x] Regenerate the API description for the changed operation docs
