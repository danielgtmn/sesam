---
type: Domain Entity
title: "Account"
description: "One way of signing in as a user, stored in auth_accounts and unique on (provider, provider_account_id)."
tags: [concept, core]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-03T12:00:00Z }
stale_after: 2027-02-28
sources:
  - id: tables-go
    resource: https://github.com/ownlabs-dev/sesam/blob/main/tables.go
    title: "tables.go"
---

# Role

The password plugin stores its argon2id hash in an account with provider
`credential` and `provider_account_id` = user ID. Later sign-in methods
(e.g. Google under `providers/`) add accounts under their own provider name.
Exposed through `sesam.Account` and `Auth.Accounts()` (added in v2).[^tables-go]

Related: [User](/concepts/user.md), [password plugin](/components/password-plugin.md).

[^tables-go]: tables.go
