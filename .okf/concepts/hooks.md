---
type: Domain Concept
title: "Hooks"
description: "Functions that let the app and plugins refuse or react to sign-ups, sign-ins, sign-outs and deletions."
tags: [concept, core, extension]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-03T12:00:00Z }
stale_after: 2027-02-28
sources:
  - id: plugin-go
    resource: https://github.com/ownlabs-dev/sesam/blob/main/plugin.go
    title: "plugin.go"
---

# Kinds

| Before (can refuse with `*sesam.Error`) | After (react only) |
|---|---|
| `BeforeCreateUser` | `AfterCreateUser` |
| `BeforeSignIn` | `AfterSignIn` |
| `BeforeDeleteUser` | `AfterSignOut`, `AfterDeleteUser` |

Registered with `Config.Hooks` or `Auth.AddHooks`. Hooks are the only way
plugins cooperate ([plugin rule](/decisions/plugins-depend-inward.md)). A
`BeforeSignIn` hook may also return `*sesam.StepRequiredError` for a second
step ([decision](/decisions/step-required-sign-in.md)).[^plugin-go]

[^plugin-go]: plugin.go
