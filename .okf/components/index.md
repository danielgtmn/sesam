# Components

* [internal/argon](argon.md) - argon2id password hashing in the same encoded format as gpanel, 64 MiB per hash, concurrency bounded by Slots.
* [Core package (sesam)](core.md) - The root package: Config, Auth, users, sessions, cookies, attempt limits, verifications, hooks, Handler and Middleware.
* [examples/basic](example-basic.md) - A minimal runnable app with SQLite used to try sesam and to test flows end to end with curl.
* [OAuth server plugin](oauthserver-plugin.md) - sesam as an OAuth 2.1 authorization server: other programs, including MCP clients, get access on behalf of a person after consent.
* [Organization plugin](organization-plugin.md) - Organizations with members, roles that grant permissions, invitations by e-mail, teams, nesting and an active organization per session.
* [Password plugin](password-plugin.md) - Sign-in with e-mail or username and password: sign-up, change, verify, reset by e-mail link, import of argon2id hashes.
* [Storage layer (ablage)](storage.md) - All data goes through ablage repositories on an ablage.Store the app passes in; sesam writes no SQL itself.
* [Two-factor plugin](twofactor-plugin.md) - Second step at sign-in: codes from an authenticator app (TOTP) or one of ten backup codes.
* [internal/v1compat](v1compat.md) - Separate Go module that builds a database with sesam v1.0.0 and proves sesam v2 keeps working with it on SQLite and Postgres.
