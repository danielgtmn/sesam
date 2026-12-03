---
type: Subsystem
title: "Storage layer (ablage)"
description: "All data goes through ablage repositories on an ablage.Store the app passes in; sesam writes no SQL itself."
resource: https://github.com/ownlabs-dev/sesam/blob/main/tables.go
tags: [component, storage, ablage]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-03T12:00:00Z }
stale_after: 2027-02-28
sources:
  - id: tables-go
    resource: https://github.com/ownlabs-dev/sesam/blob/main/tables.go
    title: "tables.go"
  - id: wiki-databases-md
    resource: https://github.com/ownlabs-dev/sesam/blob/main/wiki/Databases.md
    title: "wiki: Databases"
  - id: c-f21b72e
    resource: https://github.com/ownlabs-dev/sesam/commit/f21b72e
    title: "feat!: store data with ablage"
  - id: agents-md
    resource: https://github.com/ownlabs-dev/sesam/blob/main/AGENTS.md
    title: "AGENTS.md"
---

# Responsibility

Since v2 (commit `f21b72e`) sesam stores users, sessions, accounts and
verifications as typed `ablage.Repository[T]`; attempt counters use the store
directly with an atomic upsert. The app builds the store
(`sqlstore.New(db, sqlstore.SQLite|Postgres)` or `memstore.New()`) and passes
it as `Config.Store`, without table prefix.[^c-f21b72e]

# Tables

| Table | Concept |
|---|---|
| `auth_users` | [User](/concepts/user.md) |
| `auth_sessions` | [Session](/concepts/session.md) |
| `auth_accounts` | [Account](/concepts/account.md) |
| `auth_verifications` | [Verification](/concepts/verification.md) |
| `auth_rate_limits` | [Attempt limits](/concepts/attempt-limits.md) |
| `auth_<plugin>_…` | plugin tables, e.g. `auth_twofactor_backup_codes` |

# Rules

- SQLite stores must be opened with `_pragma=foreign_keys(1)`, else
  `sqlstore.New` refuses them.
- Inside `Store.Tx`, use the store passed to the function (and
  `repo.With(tx)`); the outer store waits forever with one SQLite connection
  or memory.[^agents-md]
- [Migrate only adds](/decisions/migrate-only-adds.md); `DDL()` prints the SQL
  for apps with their own migrations.
- What ablage lacks is added to ablage, never worked around in sesam
  ([decision](/decisions/ablage-storage.md)).
- Old databases are guarded by [v1compat](/components/v1compat.md).

# History

Replaced the v1 adapter design (`adapter`, `schema`, `sqladapter`,
`memadapter`, `adaptertest`, commit `ccebb83`), which no longer exists.

[^c-f21b72e]: feat!: store data with ablage
[^agents-md]: AGENTS.md
