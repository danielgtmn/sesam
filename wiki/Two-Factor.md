# Two-factor sign-in

`github.com/ownlabs-dev/sesam/v2/plugins/twofactor` asks for a second step at sign-in: a 6-digit code from an authenticator app (Google Authenticator, 1Password, Aegis, …) or one of ten backup codes. It works with every way of signing in (the password plugin, later others) without them knowing about it.

```go
box, err := panzerschrank.OpenKeyFile("data/secret.key") // creates the key on first start
if err != nil { … }
tf := twofactor.New(twofactor.Options{Box: box, Issuer: "My App"})
auth, err := sesam.New(sesam.Config{…, Plugins: []sesam.Plugin{pw, tf}})
```

## The key

The secret an authenticator app shares with sesam must be read back to check a code, so it cannot be hashed like a password. sesam stores it encrypted (AES-256-GCM, with [panzerschrank](https://github.com/ownlabs-dev/panzerschrank)) with a key that **the app** keeps outside the database:

- `panzerschrank.OpenKeyFile(path)` reads the key file, or creates it (mode 0600) on first start, or
- `panzerschrank.NewFromBase64(os.Getenv("…"))` takes it from the environment (`panzerschrank.GenerateKeyBase64()` makes one).

**Back the key up, apart from the database.** Without it, nobody who turned two-factor sign-in on can sign in (they get "Two-factor sign-in cannot be checked right now", the details go to the log) until an admin calls `tf.Reset`. A copy of the database alone does not reveal the secrets.

## Options

| Option | Default | Meaning |
|---|---|---|
| `Box` | required | Encrypts the app secrets, see above. |
| `Issuer` | host of `BaseURL` | Name the authenticator app shows next to the account. |
| `MaxAttempts` | 5 | Wrong codes per person within `AttemptWindow`; then codes are refused until the window ends. |
| `AttemptWindow` | 15 minutes | |
| `PendingTTL` | 5 minutes | How long the code may be entered after the password. |

## Turning it on

1. `POST /two-factor/setup` (signed in) answers `{"secret", "uri"}`. Show `uri` as a QR code, and `secret` for typing in. Calling it again replaces a secret that was not confirmed.
2. `POST /two-factor/enable {"code"}` with a code from the app turns it on and answers `{"backup_codes": [10 codes]}`. Show them once and ask the person to keep them safe; sesam stores only their hashes.

## Signing in

With two-factor sign-in on, `POST /sign-in` with the right password answers

```
202 {"code": "two_factor_required", "error": "Enter the code from your authenticator app or one of your backup codes."}
```

and sets a short-lived HttpOnly cookie (`<cookie name>_pending`). No session exists yet. Show a code field and send

```
POST /two-factor/verify {"code": "123456"}      → 200 {"user", "session"}, sets the session cookie
```

with the same cookies (same origin: automatic). The field takes an app code or a backup code (`k7qm-3xha-pd2w-n5ty`; dashes, spaces and case do not matter). After 5 minutes the waiting sign-in ends (`401 sign_in_expired`) and the person signs in again.

In Go, the sign-in returns a `*sesam.StepRequiredError` whose `Token` goes to `tf.VerifySignIn(ctx, token, code, auth.Meta(r))`:

```go
u, token, s, err := pw.SignIn(ctx, creds, auth.Meta(r))
var step *sesam.StepRequiredError
if errors.As(err, &step) {
    // ask for the code, then:
    u, token, s, err = tf.VerifySignIn(ctx, step.Token, code, auth.Meta(r))
}
```

## Codes

- App codes: TOTP (RFC 6238), SHA-1, 6 digits, 30 seconds; the codes of the period before and after are accepted too, for clocks that are a little off. Each code works once.
- Backup codes: 10, 80 bits each, stored as SHA-256. Each works once. `POST /two-factor/backup-codes {"code"}` makes 10 new ones and drops the old.
- Wrong codes are limited per person (see Options), for sign-in, turning off and new backup codes together.

## Turning it off

`POST /two-factor/disable {"code"}` needs an app code or a backup code, so a session left open on someone else's computer is not enough. For a person who lost both the app and the backup codes, an admin calls `tf.Reset(ctx, userID)` after checking who asks.

## Endpoints

| Method | Path | Body | Answer |
|---|---|---|---|
| `GET` | `/two-factor` | | `200 {"enabled", "backup_codes_left"}`, signed in |
| `POST` | `/two-factor/setup` | | `200 {"secret", "uri"}`; `409 two_factor_on` |
| `POST` | `/two-factor/enable` | `{"code"}` | `200 {"backup_codes"}`; `401 invalid_code`, `409 two_factor_not_set_up` / `two_factor_on`, `429` |
| `POST` | `/two-factor/disable` | `{"code"}` | `204`; `401 invalid_code`, `409 two_factor_off`, `429` |
| `POST` | `/two-factor/backup-codes` | `{"code"}` | `200 {"backup_codes"}`; as disable |
| `POST` | `/two-factor/verify` | `{"code"}` | `200 {"user", "session"}`, sets the cookie; `401 invalid_code` / `sign_in_expired`, `429`, `503 two_factor_unavailable` |

## Go API

`tf.Setup(ctx, user)`, `Enable(ctx, userID, code)`, `Disable(ctx, userID, code)`, `RegenerateBackupCodes(ctx, userID, code)`, `VerifySignIn(ctx, pending, code, meta)`, `Verify(ctx, userID, code)` (check a code before something the app wants confirmed), `Enabled(ctx, userID)`, `Status(ctx, userID)`, `Reset(ctx, userID)`.

## Tables

`auth_twofactor_secrets` (one row per user: the encrypted secret, when it was turned on, the last code period used) and `auth_twofactor_backup_codes` (hashes of unused codes). Both are removed with the user.
