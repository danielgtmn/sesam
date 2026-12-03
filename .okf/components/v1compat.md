---
type: Test Module
title: "internal/v1compat"
description: "Separate Go module that builds a database with sesam v1.0.0 and proves sesam v2 keeps working with it on SQLite and Postgres."
resource: https://github.com/ownlabs-dev/sesam/blob/main/internal/v1compat
tags: [component, testing, compatibility]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-03T12:00:00Z }
stale_after: 2027-02-28
sources:
  - id: internal-v1compat-v1compat_test-go
    resource: https://github.com/ownlabs-dev/sesam/blob/main/internal/v1compat/v1compat_test.go
    title: "internal/v1compat/v1compat_test.go"
  - id: c-f21b72e
    resource: https://github.com/ownlabs-dev/sesam/commit/f21b72e
    title: "feat!: store data with ablage"
---

# Why a separate module

So that sesam v2's own `go.mod` does not depend on sesam v1.[^c-f21b72e]

# What it checks

On SQLite and on Postgres with an ICU collation (to sort like real servers):
v1 sessions stay signed in, v1 password hashes verify, v1 failed-attempt
counts still count, a v1 reset link works exactly once, uniqueness holds,
deleting users and cleaning up expired data work, and every v1 index ends up
exactly once with the same definition.[^internal-v1compat-v1compat_test-go]

`make test` and CI run it.

Backs the rule [Migrate only adds](/decisions/migrate-only-adds.md) and the
v2 [storage decision](/decisions/ablage-storage.md).

[^c-f21b72e]: feat!: store data with ablage
[^internal-v1compat-v1compat_test-go]: internal/v1compat/v1compat_test.go
