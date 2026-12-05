# Ask for the factor to remove it, and offer comment actions only where they work

## Why

Removing a confirmed second factor needed only a signed-in session or a token carrying `account:read`. Somebody
holding a stolen session or such a token could strip the factor and sign in with the password alone afterwards.

The terminal interface drew task titles, comments and events as stored. A colour or hyperlink sequence in a
title reached the reader's terminal, and a colour bled into the rows after it. Errors could quote such text.

The terminal interface opened the comment edit on any comment, and listed any comment in the delete form, though
the service now lets only the author rewrite a comment and only the author or a tenant admin delete one. The
reader typed an edit that the service then refused.

## What changes

- Removing a confirmed second factor takes its current code or an unused recovery code, checked under the same
  replay and lockout rules as sign-in. An enrolment never confirmed is still dropped without one.
  `DELETE /auth/totp` reads `{"code":"..."}`; the CLI prompts for it, the browser asks in a confirm dialog, the
  terminal interface asks before its confirmation.
- The terminal interface opens the comment edit only on the reader's own comment, saying why otherwise, and
  offers a comment in the delete form only to its author or to a tenant admin not pinned to a project.
- The terminal interface draws from a service wrapper, generated over every `core.Service` method, that passes
  each result through the same escaping the command line uses, keeping newlines. Errors and status messages are
  escaped where they are drawn. Import error lines on the command line are escaped too.
- The SSH connection throttle uses the shared rate limiter that the HTTP sign-in throttle already uses. No
  behaviour change.

## Impact

- `internal/service/totp.go`, `core.Service.RemoveTOTP`, the HTTP handler, client, web, CLI and terminal
  interface.
- `api/openapi.yaml`: `DELETE /auth/totp` gains an optional request body.
