# Roadmap

## Done

- Core: users, sessions and cookies, attempt limits, one-time tokens, hooks, endpoints, middleware
- Storage on [ablage](https://github.com/danielgtmn/ablage) (SQLite, Postgres, memory), with databases of sesam 1.x carried over (v2)
- Password plugin: e-mail or username, sign-up (can be turned off), change, reset by e-mail link, importing argon2id hashes
- Two-factor sign-in: authenticator apps and backup codes ([#13](https://github.com/danielgtmn/sesam/issues/13))
- gpanel signs in through sesam ([ownpanel#81](https://github.com/danielgtmn/ownpanel/pull/81))

Every item below has an [issue](https://github.com/danielgtmn/sesam/issues).

## Next

1. **Attempt limit per account** that strangers cannot use to lock someone out ([#9](https://github.com/danielgtmn/sesam/issues/9)).
2. **E-mail confirmation** at sign-up and on change (one-time link, [#12](https://github.com/danielgtmn/sesam/issues/12)).
3. **Access tokens** (`plugins/apitoken`, [#14](https://github.com/danielgtmn/sesam/issues/14)) for scripts and CI, so gpanel's `op_…` tokens can move too.

## Later

- Passkeys (`plugins/passkey`)
- Sign-in with other services (`plugins/oauth` with `providers/google`, `providers/microsoft`, `providers/github`, …)
- Organizations with members and roles, also nested (`plugins/organization`)
- Sign-in by e-mail code or link
- A JavaScript client and UI components
- MySQL (a store in ablage)
- **sesam as an OAuth 2.1 server** (`plugins/oauthserver`, [#30](https://github.com/danielgtmn/sesam/issues/30)): other programs get access on behalf of a person, after the person agrees
- **Sign-in for MCP servers** (`plugins/mcp`, [#31](https://github.com/danielgtmn/sesam/issues/31)), on top of it, so tools like Claude or Cursor can use the app
- Acting as a sign-in server for other apps (OpenID Connect), on top of the OAuth server
