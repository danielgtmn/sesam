---
type: Domain Concept
title: "Attempt limits"
description: "Counters of failed attempts in auth_rate_limits, keyed by a SHA-256 hash of the limit key, that survive restarts."
tags: [concept, core, security]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-03T12:00:00Z }
stale_after: 2027-02-28
sources:
  - id: ratelimit-go
    resource: https://github.com/ownlabs-dev/sesam/blob/main/ratelimit.go
    title: "ratelimit.go"
  - id: plugins-password-password-go
    resource: https://github.com/ownlabs-dev/sesam/blob/main/plugins/password/password.go
    title: "plugins/password/password.go"
---

# API

`Auth.Limit(ctx, key, max, window)` counts and refuses with `ErrRateLimited`;
`ResetLimit` clears a key; `UndoLimit` takes one counted attempt back.
Windows longer than 7 days are refused; old rows are cleaned up after 7
days.[^ratelimit-go]

# Keys the password plugin uses

| Key | Limit |
|---|---|
| `password:sign-in:client:<ip>` | 20 / 15 min; success is undone |
| `password:sign-in:name:<account or name>` | 5 / 15 min; reset on success |
| `password:change:<userID>` | 5 / 15 min (also `VerifyPassword`) |

Failures count per account, so e-mail and username of one account share a
limit.[^plugins-password-password-go] See
[attempts per account](/decisions/attempts-per-account.md) and
[successful sign-in not counted](/decisions/successful-sign-in-not-counted.md).

# Open

Roadmap #9: an account limit that strangers cannot use to lock someone out
([roadmap](/initiatives/roadmap.md)).

[^ratelimit-go]: ratelimit.go
[^plugins-password-password-go]: plugins/password/password.go
