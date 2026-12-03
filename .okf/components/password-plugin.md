---
type: Go Package
title: "Password plugin"
description: "Sign-in with e-mail or username and password: sign-up, change, verify, reset by e-mail link, import of argon2id hashes."
resource: https://github.com/ownlabs-dev/sesam/blob/main/plugins/password
tags: [component, plugin, password]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-03T12:00:00Z }
stale_after: 2027-02-28
sources:
  - id: plugins-password-password-go
    resource: https://github.com/ownlabs-dev/sesam/blob/main/plugins/password/password.go
    title: "plugins/password/password.go"
  - id: plugins-password-routes-go
    resource: https://github.com/ownlabs-dev/sesam/blob/main/plugins/password/routes.go
    title: "plugins/password/routes.go"
  - id: wiki-password-md
    resource: https://github.com/ownlabs-dev/sesam/blob/main/wiki/Password.md
    title: "wiki: Password"
  - id: c-0c80cd9
    resource: https://github.com/ownlabs-dev/sesam/commit/0c80cd9
    title: "feat(password)!: VerifyPassword, ResetPassword returns the user, fair client limit"
---

# Responsibility

`password.New(Options)` is a [plugin](/concepts/plugin.md) that stores an
argon2id hash in an [account](/concepts/account.md) with provider
`credential`. Hashing lives in [internal/argon](/components/argon.md).

# Options and defaults

| Option | Default / meaning |
|---|---|
| `Identifier` | `Email`, `Username` or `EmailOrUsername` |
| `DisableSignUp` | sign-up endpoint off |
| `MinLength` / `MaxLength` | 10 / 200 characters |
| `MaxAttemptsPerName` | 5 per `AttemptWindow` |
| `MaxAttemptsPerClient` | 20 per `AttemptWindow` |
| `AttemptWindow` | 15 minutes |
| `ResetURL` + `Config.SendEmail` | turn on reset by e-mail link |
| `ResetTTL` | 1 hour |
| `ResetEmail` | replaces the default English text/HTML mail |
| `Mailer` | deprecated, use `Config.SendEmail` |

Values from `password.go`.[^plugins-password-password-go]

# Endpoints

`POST /sign-up`, `/sign-in`, `/change-password`, `/request-password-reset`,
`/reset-password`.[^plugins-password-routes-go]

# Behaviour worth knowing

- Unknown name and wrong password give the same answer in the same time
  ([anti-enumeration](/decisions/anti-enumeration.md)).
- Failed attempts count per account, so e-mail and username share one limit
  ([decision](/decisions/attempts-per-account.md)); a successful sign-in is
  taken back from the client limit with `UndoLimit`
  ([decision](/decisions/successful-sign-in-not-counted.md)).
- `ChangePassword` ends the user's other sessions; `VerifyPassword` checks
  the current password (e.g. before an e-mail change) and is limited like
  `ChangePassword`; `ResetPassword` returns `(sesam.User, error)`.[^c-0c80cd9]
- Reset is offered only when mail can be sent ([app sends mail](/decisions/app-sends-mail.md)).

[^plugins-password-password-go]: plugins/password/password.go
[^plugins-password-routes-go]: plugins/password/routes.go
[^c-0c80cd9]: feat(password)!: VerifyPassword, ResetPassword returns the user, fair client limit
