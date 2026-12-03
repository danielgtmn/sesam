---
type: Initiative
title: "Two-factor sign-in (#13)"
description: "Authenticator apps and backup codes as a second step; merged in PR #29, released in v2.1.0."
tags: [initiative, twofactor]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-03T12:00:00Z }
stale_after: 2027-02-28
sources:
  - id: c-7a4939e
    resource: https://github.com/ownlabs-dev/sesam/commit/7a4939e
    title: "feat(twofactor): authenticator apps and backup codes"
  - id: pr-29
    resource: https://github.com/ownlabs-dev/sesam/pull/29
    title: "PR #29: two-factor sign-in"
  - id: wiki-roadmap-md
    resource: https://github.com/ownlabs-dev/sesam/blob/main/wiki/Roadmap.md
    title: "wiki: Roadmap"
---

# State

Done: merged into main as commit `7a4939e` (PR #29, closes #13), tested on
memory, SQLite and Postgres, with curl steps in `examples/basic`.[^pr-29]
Released in v2.1.0 ([releasing](/processes/release.md)); gpanel adopts it in
ownpanel#36.

# Result

See [two-factor plugin](/components/twofactor-plugin.md),
[step-required sign-in](/decisions/step-required-sign-in.md),
[TOTP with the standard library](/decisions/totp-stdlib.md).

[^pr-29]: PR #29: two-factor sign-in
