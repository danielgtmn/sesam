---
type: Decision
title: "TOTP with the standard library only"
description: "Two-factor codes are computed in-house per RFC 6238 instead of using a third-party TOTP package."
tags: [decision, security, twofactor, dependencies]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-03T12:00:00Z }
stale_after: 2027-02-28
sources:
  - id: plugins-twofactor-totp-go
    resource: https://github.com/ownlabs-dev/sesam/blob/main/plugins/twofactor/totp.go
    title: "plugins/twofactor/totp.go"
  - id: agents-md
    resource: https://github.com/ownlabs-dev/sesam/blob/main/AGENTS.md
    title: "AGENTS.md"
---

# Decision

RFC 6238 with SHA-1, 6 digits, 30 s, ±1 step, last used step stored against
replays, about a page of standard-library code.[^plugins-twofactor-totp-go]

# Why

The [dependency policy](/decisions/dependency-policy.md) prefers the standard
library; TOTP is small and well specified.[^agents-md] Secrets are sealed
with panzerschrank, whose `Box` the app passes in.

[^plugins-twofactor-totp-go]: plugins/twofactor/totp.go
[^agents-md]: AGENTS.md
