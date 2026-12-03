---
type: Decision
title: "Plugins depend inward and cooperate through hooks"
description: "Plugins import the core; the core never imports a plugin; plugins never import each other."
tags: [decision, architecture, plugins]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-03T12:00:00Z }
stale_after: 2027-02-28
sources:
  - id: agents-md
    resource: https://github.com/ownlabs-dev/sesam/blob/main/AGENTS.md
    title: "AGENTS.md"
  - id: c-7a4939e
    resource: https://github.com/ownlabs-dev/sesam/commit/7a4939e
    title: "feat(twofactor): authenticator apps and backup codes"
---

# Decision

Dependencies point inward. Plugins write no SQL, declare their tables on
`Auth.Store()` in `Init`, and cooperate only through [hooks](/concepts/hooks.md).
[^agents-md]

# Why

Keeps the core small and ignorant of which plugins exist, so apps pick only
what they need. When a plugin needs something from the core, the core grows
a general mechanism (e.g. `StepRequiredError` and `CheckVerification` for
[two-factor](/components/twofactor-plugin.md)) rather than knowing the
plugin; the password plugin does not know about two-factor.[^c-7a4939e]

[^agents-md]: AGENTS.md
[^c-7a4939e]: feat(twofactor): authenticator apps and backup codes
