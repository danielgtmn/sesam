---
type: Decision
title: "Failed attempts count per account"
description: "Trying the e-mail address and the username of one account shares a single attempt limit."
tags: [decision, security, password, rate-limit]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-03T12:00:00Z }
stale_after: 2027-02-28
sources:
  - id: plugins-password-password-go
    resource: https://github.com/ownlabs-dev/sesam/blob/main/plugins/password/password.go
    title: "plugins/password/password.go"
  - id: c-4ec020a
    resource: https://github.com/ownlabs-dev/sesam/commit/4ec020a
    title: "feat(password): sign in with the e-mail address or the username"
---

# Decision

Commit `4ec020a` added `Identifier: EmailOrUsername` and keyed the name limit
to the account, so both identifiers share one limit.[^plugins-password-password-go]

# Why

With a key per identifier string, alternating between e-mail and username
doubled the attempts an attacker gets.[^c-4ec020a]

See [attempt limits](/concepts/attempt-limits.md).

[^plugins-password-password-go]: plugins/password/password.go
[^c-4ec020a]: feat(password): sign in with the e-mail address or the username
