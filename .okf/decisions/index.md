# Decisions

* [Store data with ablage (v2)](ablage-storage.md) - sesam dropped its own adapter layer and stores everything through ablage repositories; module path became /v2.
* [Same answer and same time for unknown names and wrong passwords](anti-enumeration.md) - Sign-in must not reveal whether an account exists, neither by message nor by timing.
* [The app sends mail, sesam never does](app-sends-mail.md) - sesam composes mails but the host app delivers them through Config.SendEmail; no built-in SMTP.
* [Failed attempts count per account](attempts-per-account.md) - Trying the e-mail address and the username of one account shares a single attempt limit.
* [DeleteUser removes core rows itself](delete-user-without-cascade.md) - Core tables reference users without cascade, so DeleteUser deletes sessions, accounts and verifications in code.
* [Few dependencies, no drivers, no GPL](dependency-policy.md) - Prefer the standard library, no database drivers in non-test code, no GPL/AGPL dependencies.
* [A breaking release changes the module path](major-version-module-path.md) - A commit with ! tags a new major version, so the same PR must move the module path to the next /vN.
* [Migrate only adds; old databases keep working](migrate-only-adds.md) - Migrate creates tables, fields and indexes but never renames or drops a released field; sesam 1.x data stays readable.
* [MCP support lives in the OAuth server plugin](mcp-in-oauthserver.md) - Protected resource metadata and the MCP challenge are part of plugins/oauthserver instead of a separate plugins/mcp.
* [OAuth tokens are random and stored hashed, not JWTs](oauth-tokens-hashed.md) - Access and refresh tokens are opaque random strings stored as SHA-256, like sessions; other servers check them by introspection.
* [The organization plugin checks permissions](organization-permissions.md) - Inside organizations sesam decides what a member may do, with roles that grant permissions the app can extend; elsewhere the app still decides.
* [Plugins depend inward and cooperate through hooks](plugins-depend-inward.md) - Plugins import the core; the core never imports a plugin; plugins never import each other.
* [Public endpoints skip the origin check and allow CORS](public-endpoints.md) - Router.HandlePublic registers endpoints any site may call, without cookies; used for OAuth token, revocation, introspection and registration.
* [Release by hand from main](release-from-main.md) - Releases are started manually on main; the version comes from the Conventional Commits since the last tag.
* [Second sign-in steps through StepRequiredError](step-required-sign-in.md) - A BeforeSignIn hook can demand another step; the core answers 202 with a pending cookie and creates no session yet.
* [Successful sign-ins do not count against the client limit](successful-sign-in-not-counted.md) - Auth.UndoLimit takes a counted attempt back after a correct password, so people behind one address are not locked out.
* [TOTP with the standard library only](totp-stdlib.md) - Two-factor codes are computed in-house per RFC 6238 instead of using a third-party TOTP package.
