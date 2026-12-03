---
type: Decision
title: "Store data with ablage (v2)"
description: "sesam dropped its own adapter layer and stores everything through ablage repositories; module path became /v2."
tags: [decision, storage, breaking]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-03T12:00:00Z }
stale_after: 2027-02-28
sources:
  - id: c-f21b72e
    resource: https://github.com/ownlabs-dev/sesam/commit/f21b72e
    title: "feat!: store data with ablage"
  - id: agents-md
    resource: https://github.com/ownlabs-dev/sesam/blob/main/AGENTS.md
    title: "AGENTS.md"
  - id: wiki-upgrading-to-v2-md
    resource: https://github.com/ownlabs-dev/sesam/blob/main/wiki/Upgrading-to-v2.md
    title: "wiki: Upgrading to v2"
---

# Decision

Commit `f21b72e` (`feat!`, PR #26, released as v2.0.0) removed the `adapter`,
`schema` and adapters packages; data goes through `ablage` (`Store`,
`Repository[T]`, `Table`/`Field`, `Cond`). Plugins declare tables in `Init`.
[^c-f21b72e]

# Why

sesam keeps its data in the app's own database through ablage, a separate
module of the same maintainer, instead of maintaining a storage layer of its
own. What ablage lacks is added to ablage (own PR and release, then a bump
here), never worked around in sesam.[^agents-md]

# Consequences

`Config.Adapter` → `Config.Store`, `Auth.Adapter` → `Auth.Store`,
`Auth.Tables` and `Plugin.Schema` removed, `ErrConflict` → `ErrDuplicate`,
`Table*` constants carry `auth_`, new `Account`, `Auth.Accounts`,
`Auth.ImportSession`. Databases from 1.x keep working, proven by
[v1compat](/components/v1compat.md). Guide: `wiki/Upgrading-to-v2.md`.

Supersedes the adapter design from commit `ccebb83`. See
[storage layer](/components/storage.md),
[major version in module path](/decisions/major-version-module-path.md).

[^c-f21b72e]: feat!: store data with ablage
[^agents-md]: AGENTS.md
