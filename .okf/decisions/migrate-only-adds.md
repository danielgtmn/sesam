---
type: Decision
title: "Migrate only adds; old databases keep working"
description: "Migrate creates tables, fields and indexes but never renames or drops a released field; sesam 1.x data stays readable."
tags: [decision, storage, compatibility]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-03T12:00:00Z }
stale_after: 2027-02-28
sources:
  - id: agents-md
    resource: https://github.com/ownlabs-dev/sesam/blob/main/AGENTS.md
    title: "AGENTS.md"
  - id: internal-v1compat-v1compat_test-go
    resource: https://github.com/ownlabs-dev/sesam/blob/main/internal/v1compat/v1compat_test.go
    title: "internal/v1compat/v1compat_test.go"
---

# Decision

`Migrate` only adds. Table and column names, types and stored values of
sesam 1.x stay readable (bools, microsecond integers in SQLite vs
`TIMESTAMPTZ` in Postgres, empty e-mail/username as NULL).[^agents-md]

# Why

Apps upgrade by bumping a version, not by running a data migration someone
has to test. [v1compat](/components/v1compat.md) proves it on SQLite and
Postgres.[^internal-v1compat-v1compat_test-go]

Related: [delete user without cascade](/decisions/delete-user-without-cascade.md).

[^agents-md]: AGENTS.md
[^internal-v1compat-v1compat_test-go]: internal/v1compat/v1compat_test.go
