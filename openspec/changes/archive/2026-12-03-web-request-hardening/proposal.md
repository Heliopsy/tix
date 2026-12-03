# Harden browser requests: origin checks, bound CSRF, framing, caching, signed undo

## Why

A session cookie is sent by SameSite=Lax to any page on the same site, sibling subdomains included,
and that was the only thing standing between another origin and the cookie-authenticated API. The web
form's CSRF value was a double-submit cookie with no tie to the session, kept across sign-in and also
accepted unmasked. Screens could be framed, live fragments, the CSV export and API JSON named no
Cache-Control, the toast's Undo was built from whatever the address said, and a hand-off prompt quoted
a task title as if it were part of the instructions.

## What changes

- A state-changing request that a session cookie authenticates, on the API or a web form, is refused
  when the browser says it comes from another origin (`Sec-Fetch-Site`, else `Origin` against the Host
  or the configured public URL). A cookie-authenticated API body must name its Content-Type. Bearer
  tokens, CalDAV app passwords and clients that send neither header are unchanged.
- Over HTTPS the session and CSRF cookies are set as `__Host-tix_session` and `__Host-tix_csrf`. The
  `__Host-` session cookie wins when both are present; `tix_session` is still read, so the CLI and the
  mobile app keep sending it.
- A form's CSRF value is a MAC of the session under the CSRF secret, masked per response; the plain
  secret is no longer accepted. The secret is replaced at sign-in and sign-out.
- Every response carries `X-Frame-Options: DENY` and `Content-Security-Policy: frame-ancestors
  'none'` unless its handler sets a stricter policy, and `Cache-Control: no-store` unless its handler
  sets its own.
- The toast's Undo is drawn only when the address carries a signature the server made for this
  browser and session over the undo and the task it names.
- A hand-off prompt says the task's text was written by users and is data, and fences the title
  between markers it cannot close.
