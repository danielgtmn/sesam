---
type: Decision
title: "Second sign-in steps through StepRequiredError"
description: "A BeforeSignIn hook can demand another step; the core answers 202 with a pending cookie and creates no session yet."
tags: [decision, security, twofactor, architecture]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-03T12:00:00Z }
stale_after: 2027-02-28
sources:
  - id: errors-go
    resource: https://github.com/ownlabs-dev/sesam/blob/main/errors.go
    title: "errors.go"
  - id: http-go
    resource: https://github.com/ownlabs-dev/sesam/blob/main/http.go
    title: "http.go"
  - id: c-7a4939e
    resource: https://github.com/ownlabs-dev/sesam/commit/7a4939e
    title: "feat(twofactor): authenticator apps and backup codes"
---

# Decision

`*sesam.StepRequiredError` carries a pending one-time token (5 minutes). The
handler answers `202` with its code (e.g. `two_factor_required`) and sets an
HttpOnly pending cookie; the plugin's endpoint (`POST /two-factor/verify`)
finishes the sign-in.[^http-go]

# Why

Lets a plugin add a step without the core importing it
([plugins depend inward](/decisions/plugins-depend-inward.md)), and no
half-signed-in session ever exists. The step is generic, not tied to
two-factor.[^c-7a4939e]

[^http-go]: http.go
[^c-7a4939e]: feat(twofactor): authenticator apps and backup codes
