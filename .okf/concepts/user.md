---
type: Domain Entity
title: "User"
description: "A person, stored in auth_users, identified by an e-mail address, a username, or both."
tags: [concept, core]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-03T12:00:00Z }
stale_after: 2027-02-28
sources:
  - id: user-go
    resource: https://github.com/ownlabs-dev/sesam/blob/main/user.go
    title: "user.go"
---

# Schema

| Field | Notes |
|---|---|
| `ID` | from `NewID` |
| `Email` | nullable, unique; empty stored as NULL |
| `EmailVerified` | bool |
| `Username` | nullable, unique; empty stored as NULL |
| `Name` | display name |
| timestamps | created / updated |

# Lifecycle

Created by sign-up (a plugin) or `CreateUser` (setup, admin). `DeleteUser`
removes sessions, accounts and verifications itself
([why](/decisions/delete-user-without-cascade.md)); plugin tables go with the
user by cascade. Hooks can refuse creation and deletion
([Hooks](/concepts/hooks.md)).[^user-go]

[^user-go]: user.go
