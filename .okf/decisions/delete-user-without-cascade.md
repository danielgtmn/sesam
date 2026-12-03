---
type: Decision
title: "DeleteUser removes core rows itself"
description: "Core tables reference users without cascade, so DeleteUser deletes sessions, accounts and verifications in code."
tags: [decision, storage, compatibility]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-03T12:00:00Z }
stale_after: 2027-02-28
sources:
  - id: agents-md
    resource: https://github.com/ownlabs-dev/sesam/blob/main/AGENTS.md
    title: "AGENTS.md"
  - id: user-go
    resource: https://github.com/ownlabs-dev/sesam/blob/main/user.go
    title: "user.go"
---

# Decision

sesam's core tables keep their references to users without `cascade`;
`DeleteUser` removes sessions, accounts and verifications itself. Plugin
tables (new, no v1 history) do use `cascade`.[^agents-md]

# Why

v1 tables had no cascade, and [Migrate only adds](/decisions/migrate-only-adds.md),
so it can never change an existing column to add one.[^agents-md]

[^agents-md]: AGENTS.md
