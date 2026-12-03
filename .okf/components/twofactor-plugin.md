---
type: Go Package
title: "Two-factor plugin"
description: "Second step at sign-in: codes from an authenticator app (TOTP) or one of ten backup codes."
resource: https://github.com/ownlabs-dev/sesam/blob/main/plugins/twofactor
tags: [component, plugin, twofactor, totp]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-03T12:00:00Z }
stale_after: 2027-02-28
sources:
  - id: plugins-twofactor-twofactor-go
    resource: https://github.com/ownlabs-dev/sesam/blob/main/plugins/twofactor/twofactor.go
    title: "plugins/twofactor/twofactor.go"
  - id: plugins-twofactor-routes-go
    resource: https://github.com/ownlabs-dev/sesam/blob/main/plugins/twofactor/routes.go
    title: "plugins/twofactor/routes.go"
  - id: wiki-two-factor-md
    resource: https://github.com/ownlabs-dev/sesam/blob/main/wiki/Two-Factor.md
    title: "wiki: Two-Factor"
  - id: c-7a4939e
    resource: https://github.com/ownlabs-dev/sesam/commit/7a4939e
    title: "feat(twofactor): authenticator apps and backup codes"
---

# Responsibility

`twofactor.New(Options{Box: box, Issuer: "…"})` adds a second step after a
correct password. Merged in commit `7a4939e` (PR #29, closes #13).
[^plugins-twofactor-twofactor-go]

# How it works

- TOTP per RFC 6238 with the standard library only: SHA-1, 6 digits,
  30-second steps, ±1 step, the last used step is stored against replays
  ([decision](/decisions/totp-stdlib.md)).[^c-7a4939e]
- App secrets are sealed with the app's `*panzerschrank.Box` (required),
  seal name `"twofactor:" + userID`, because they must be read back.
  Backup codes (`BackupCodeCount = 10`) are stored as SHA-256 hashes in
  `auth_twofactor_backup_codes`.[^plugins-twofactor-twofactor-go]
- At sign-in, a `BeforeSignIn` hook returns `*sesam.StepRequiredError`; the
  core answers `202` with `two_factor_required` and a short-lived HttpOnly
  pending cookie (`PendingTTL` 5 minutes, verification purpose
  `twofactor-sign-in`). No session exists until `POST /two-factor/verify`
  ([decision](/decisions/step-required-sign-in.md)).
- Disabling and new backup codes need a valid code and are rate limited per
  user (`AttemptWindow` 15 minutes).

# Endpoints

| Method | Path | |
|---|---|---|
| GET | `/two-factor` | `{enabled, backup_codes_left}` |
| POST | `/two-factor/setup` | otpauth URI to scan |
| POST | `/two-factor/enable` | `{code}` → `{backup_codes}` |
| POST | `/two-factor/disable` | `{code}` |
| POST | `/two-factor/backup-codes` | `{code}` → new `{backup_codes}` |
| POST | `/two-factor/verify` | finishes a waiting sign-in |

[^plugins-twofactor-routes-go]

# Core additions it needed

`StepRequiredError`, helpers for the pending cookie, and
`Auth.CheckVerification` (reads a verification without using it up), so a
plugin can interrupt sign-in without the core knowing the plugin.

[^plugins-twofactor-twofactor-go]: plugins/twofactor/twofactor.go
[^plugins-twofactor-routes-go]: plugins/twofactor/routes.go
[^c-7a4939e]: feat(twofactor): authenticator apps and backup codes
