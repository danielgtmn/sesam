---
type: Initiative
title: "Two-factor sign-in (#13)"
description: "Authenticator apps and backup codes as a second step; merged in PR #29, not yet in a release."
tags: [initiative, twofactor]
generated: { by: claude-code/claude-opus-5-5, at: 2026-11-28T20:19:14Z }
stale_after: 2027-02-28
sources:
  - id: c-7a4939e
    resource: https://github.com/danielgtmn/sesam/commit/7a4939e
    title: "feat(twofactor): authenticator apps and backup codes"
  - id: pr-29
    resource: https://github.com/danielgtmn/sesam/pull/29
    title: "PR #29: two-factor sign-in"
  - id: wiki-roadmap-md
    resource: https://github.com/danielgtmn/sesam/blob/main/wiki/Roadmap.md
    title: "wiki: Roadmap"
---

# State

Done: merged into main as commit `7a4939e` (PR #29, closes #13), tested on
memory, SQLite and Postgres, with curl steps in `examples/basic`.[^pr-29]
At the time of writing, no release after v2.0.0 has been cut, so apps get it
with the next release ([releasing](/processes/release.md)).

# Result

See [two-factor plugin](/components/twofactor-plugin.md),
[step-required sign-in](/decisions/step-required-sign-in.md),
[TOTP with the standard library](/decisions/totp-stdlib.md).

[^pr-29]: PR #29: two-factor sign-in
