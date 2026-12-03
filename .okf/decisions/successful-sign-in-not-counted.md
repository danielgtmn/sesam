---
type: Decision
title: "Successful sign-ins do not count against the client limit"
description: "Auth.UndoLimit takes a counted attempt back after a correct password, so people behind one address are not locked out."
tags: [decision, security, password, rate-limit, breaking]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-03T12:00:00Z }
stale_after: 2027-02-28
sources:
  - id: ratelimit-go
    resource: https://github.com/ownlabs-dev/sesam/blob/main/ratelimit.go
    title: "ratelimit.go"
  - id: c-0c80cd9
    resource: https://github.com/ownlabs-dev/sesam/commit/0c80cd9
    title: "feat(password)!: VerifyPassword, ResetPassword returns the user, fair client limit"
---

# Decision

Commit `0c80cd9` (`feat(password)!`, closes #8, #10, #11): after a successful
sign-in the client attempt is undone with the new `Auth.UndoLimit`. Same
commit: `VerifyPassword` added, `ResetPassword` returns `(sesam.User, error)`.
[^c-0c80cd9]

# Why

Found while moving gpanel onto sesam (ownpanel#81): many people behind one
address should not be turned away because their correct sign-ins used up
the client budget.

[^c-0c80cd9]: feat(password)!: VerifyPassword, ResetPassword returns the user, fair client limit
