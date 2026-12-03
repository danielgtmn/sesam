---
type: Domain Entity
title: "Session"
description: "A signed-in state: an HttpOnly cookie with a random token, of which only the SHA-256 hash is stored in auth_sessions."
tags: [concept, core, security]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-03T12:00:00Z }
stale_after: 2027-02-28
sources:
  - id: session-go
    resource: https://github.com/ownlabs-dev/sesam/blob/main/session.go
    title: "session.go"
  - id: sesam-go
    resource: https://github.com/ownlabs-dev/sesam/blob/main/sesam.go
    title: "sesam.go"
---

# How it works

- The cookie carries a 43-character (256-bit) token from `NewToken`; the row
  ID is its SHA-256 hex (`HashToken`), so a leaked database gives no usable
  tokens.[^session-go]
- Ends after `IdleTimeout` without use (3 days) or `MaxLifetime` after sign-in
  (30 days), whichever comes first.[^sesam-go]
- Cookie `sesam_session`, `__Host-` prefix and Secure with https.
- People can list and end their sessions (`/sessions`, `/sessions/revoke`,
  `/sessions/revoke-others`); a password change ends the others.
- `Auth.ImportSession` brings in sessions from an app's old sign-in code
  (used by gpanel); their IDs only need to be non-empty.

Related: [User](/concepts/user.md), [core](/components/core.md).

[^session-go]: session.go
[^sesam-go]: sesam.go
