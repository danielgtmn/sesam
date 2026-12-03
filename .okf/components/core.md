---
type: Go Package
title: "Core package (sesam)"
description: "The root package: Config, Auth, users, sessions, cookies, attempt limits, verifications, hooks, Handler and Middleware."
resource: https://github.com/ownlabs-dev/sesam/blob/main/sesam.go
tags: [component, core]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-03T12:00:00Z }
stale_after: 2027-02-28
sources:
  - id: sesam-go
    resource: https://github.com/ownlabs-dev/sesam/blob/main/sesam.go
    title: "sesam.go"
  - id: http-go
    resource: https://github.com/ownlabs-dev/sesam/blob/main/http.go
    title: "http.go"
---

# Responsibility

The hub every plugin builds on. `sesam.New(Config)` builds an `Auth` without
touching the database; `Auth.Migrate(ctx)` creates the `auth_*` tables
(only ever adding, see [Migrate only adds](/decisions/migrate-only-adds.md)).
`Auth.Handler()` serves the endpoints under `Config.BasePath` (default
`/api/auth`), `Auth.Middleware(next)` resolves the session cookie and puts the
user into the request context (`sesam.FromContext`).[^sesam-go]

# Files

| File | Holds |
|---|---|
| `sesam.go` | `Config`, `Auth`, `New`, `Migrate`, `DDL`, cleanup, `Handler`, `Middleware` |
| `plugin.go` | `Plugin`, `RoutesPlugin`, `Hooks`, `NewID`, `NewToken`, `HashToken` |
| `tables.go` | `auth_*` row structs and their ablage repositories |
| `user.go` | [users](/concepts/user.md), `CreateUser`, `DeleteUser` |
| `session.go` | [sessions](/concepts/session.md) and cookies, `ImportSession` |
| `ratelimit.go` | [attempt limits](/concepts/attempt-limits.md), `UndoLimit`, [verifications](/concepts/verification.md), `CheckVerification` |
| `errors.go` | [`*sesam.Error`](/concepts/error.md), sentinels, `StepRequiredError` |
| `email.go` | the `Email` type handed to `Config.SendEmail` |
| `http.go` | `Router` and the core endpoints |

# Core endpoints

| Method | Path | |
|---|---|---|
| GET | `/session` | current user and session |
| POST | `/sign-out` | end this session |
| GET | `/sessions` | list own sessions |
| POST | `/sessions/revoke` | end one session |
| POST | `/sessions/revoke-others` | end all other sessions |

Plugins add more, e.g. [password](/components/password-plugin.md) and
[two-factor](/components/twofactor-plugin.md).[^http-go]

# Config defaults

| Field | Default |
|---|---|
| `BasePath` | `/api/auth` |
| `Session.IdleTimeout` | 3 days (capped at `MaxLifetime`) |
| `Session.MaxLifetime` | 30 days |
| `Cookie.Name` | `sesam_session`, `__Host-` prefix with an https `BaseURL` |

Required: `Store` (an `ablage.Store`) and `BaseURL`. Changing requests must
come from the `BaseURL` origin or a `TrustedOrigin`, optionally with a
`RequireHeader`.[^sesam-go]

# Relationships

Depends on the [storage layer](/components/storage.md). Never imports a
plugin ([plugin rule](/decisions/plugins-depend-inward.md)).

[^sesam-go]: sesam.go
[^http-go]: http.go
