---
type: Decision
title: "OAuth tokens are random and stored hashed, not JWTs"
description: "Access and refresh tokens are opaque random strings stored as SHA-256, like sessions; other servers check them by introspection."
tags: [decision, security, oauth]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-03T12:00:00Z }
stale_after: 2027-02-28
sources:
  - id: issue-30
    resource: https://github.com/ownlabs-dev/sesam/issues/30
    title: "feat(oauthserver): sesam as an OAuth 2.1 server for other programs"
  - id: token-go
    resource: https://github.com/ownlabs-dev/sesam/blob/main/plugins/oauthserver/token.go
    title: "plugins/oauthserver/token.go"
---

# Decision

Access and refresh tokens are 256-bit random strings; only their SHA-256 is
stored. Resource servers in the app check them with `Protect`/`Verify`
against the database; servers elsewhere use introspection (RFC 7662).
Signed tokens (JWT with a key endpoint) may come later.[^issue-30]

# Why

Same model as [sessions](/concepts/session.md): a stolen database gives no
usable tokens, and revoking (withdrawn consent, refresh token reuse) takes
effect at once instead of at expiry. The first users (gpanel's MCP server)
run in the same app, so they need no self-contained tokens. Better Auth uses
JWTs here; this is a deliberate difference.[^token-go]

[^issue-30]: Decided on issue #30
[^token-go]: plugins/oauthserver/token.go
