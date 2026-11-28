# Concepts

* [Account](account.md) - One way of signing in as a user, stored in auth_accounts and unique on (provider, provider_account_id).
* [Attempt limits](attempt-limits.md) - Counters of failed attempts in auth_rate_limits, keyed by a SHA-256 hash of the limit key, that survive restarts.
* [sesam.Error](error.md) - Errors meant for people: a readable sentence, a stable code for programs, and the HTTP status.
* [Hooks](hooks.md) - Functions that let the app and plugins refuse or react to sign-ups, sign-ins, sign-outs and deletions.
* [Plugin](plugin.md) - A way of signing in (or other feature) attached to the core: ID, Init, optionally Routes.
* [Session](session.md) - A signed-in state: an HttpOnly cookie with a random token, of which only the SHA-256 hash is stored in auth_sessions.
* [User](user.md) - A person, stored in auth_users, identified by an e-mail address, a username, or both.
* [Verification (one-time token)](verification.md) - A one-time token with a purpose and an expiry, stored as a SHA-256 hash in auth_verifications.
