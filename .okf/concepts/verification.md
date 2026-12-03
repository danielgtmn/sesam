---
type: Domain Entity
title: "Verification (one-time token)"
description: "A one-time token with a purpose and an expiry, stored as a SHA-256 hash in auth_verifications."
tags: [concept, core, security]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-03T12:00:00Z }
stale_after: 2027-02-28
sources:
  - id: ratelimit-go
    resource: https://github.com/ownlabs-dev/sesam/blob/main/ratelimit.go
    title: "ratelimit.go"
---

# Schema

| Field | Notes |
|---|---|
| `Purpose` | e.g. password reset, `twofactor-sign-in` |
| `Identifier` | what it is for, e.g. a user ID |
| `ExpiresAt` | password reset default 1 hour; two-factor pending 5 minutes |

Only the hash of the token is stored. Using a token consumes it;
`Auth.CheckVerification` reads one without consuming it (added for
[two-factor](/components/twofactor-plugin.md)).[^ratelimit-go]

[^ratelimit-go]: ratelimit.go
