---
type: Domain Concept
title: "sesam.Error"
description: "Errors meant for people: a readable sentence, a stable code for programs, and the HTTP status."
tags: [concept, core, errors]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-03T12:00:00Z }
stale_after: 2027-02-28
sources:
  - id: errors-go
    resource: https://github.com/ownlabs-dev/sesam/blob/main/errors.go
    title: "errors.go"
  - id: agents-md
    resource: https://github.com/ownlabs-dev/sesam/blob/main/AGENTS.md
    title: "AGENTS.md"
---

# Schema

    type Error struct {
        Status  int    // HTTP status the handler answers with
        Code    string // stable, e.g. "invalid_credentials"
        Message string // a sentence about the effect
    }

`errors.Is` matches on `Code`. Sentinels include `ErrInvalidCredentials`
("The name or password is wrong."), `ErrUnauthenticated`, `ErrNotFound`,
`ErrRateLimited`.[^errors-go]

# Rules

- The message describes the effect, never the technology ("This link is
  invalid or has expired", not "verification row not found").
- Messages never reveal whether an account exists.
- Every other error is internal: logged to `Config.Logger`, never shown.[^agents-md]

`StepRequiredError` (same file) is not shown as an error; it makes the handler
answer `202` for a second step.

[^errors-go]: errors.go
[^agents-md]: AGENTS.md
