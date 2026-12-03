---
type: Decision
title: "Few dependencies, no drivers, no GPL"
description: "Prefer the standard library, no database drivers in non-test code, no GPL/AGPL dependencies."
tags: [decision, dependencies, licensing]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-03T12:00:00Z }
stale_after: 2027-02-28
sources:
  - id: agents-md
    resource: https://github.com/ownlabs-dev/sesam/blob/main/AGENTS.md
    title: "AGENTS.md"
  - id: go-mod
    resource: https://github.com/ownlabs-dev/sesam/blob/main/go.mod
    title: "go.mod"
---

# Decision

- New dependencies need a good reason; prefer the standard library.
- No database drivers in non-test code (examples aside); apps pass a
  `*sql.DB`. `pgx/v5` and `modernc.org/sqlite` are for tests.
- No GPL/AGPL dependencies: sesam is Apache-2.0.
- GitHub Actions pinned to commit SHAs with a version comment.[^agents-md]

Direct dependencies today: ablage, panzerschrank, `golang.org/x/crypto`,
plus the test drivers.[^go-mod]

[^agents-md]: AGENTS.md
[^go-mod]: go.mod
