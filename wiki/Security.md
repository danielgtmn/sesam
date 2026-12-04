# Security

What sesam does, and what remains the app's job.

## Passwords

- Hashed with **argon2id** (64 MiB, 2 passes, 2 lanes, 16-byte salt). At most `HashConcurrency` hashes run at once, so a flood of sign-ins cannot exhaust memory. Only binaries built by `go test` hash with the cheapest parameters, to keep tests fast; verification always reads the parameters from the stored hash.
- Never stored, logged or returned. Overlong inputs are refused before hashing.
- **Unknown names and wrong passwords** give the same answer and take the same time (a hash is checked either way).
- **Attempt limits**: 5 failures per account and 20 failures per client address within 15 minutes by default; successful sign-ins do not count. They are stored, so they survive restarts and apply across all instances.

## Sessions

- The cookie holds 32 random bytes. The database holds only their SHA-256, so a copy of the database does not let anyone sign in.
- The cookie is `HttpOnly`, `SameSite=Lax` by default, `Path=/`, and with https `Secure` with the `__Host-` prefix (no `Domain`, so subdomains cannot set or read it).
- Sessions end after an idle time (3 days) and a maximum lifetime (30 days). Changing a password ends the other sessions; setting or resetting it ends all of them.

## Two-factor sign-in

- With the [[two-factor plugin|Two-Factor]] on, a right password creates no session: the sign-in waits up to 5 minutes for a code, identified by a one-time token in an HttpOnly cookie (only its SHA-256 is stored).
- The authenticator app secret is stored encrypted (AES-256-GCM via panzerschrank, bound to the user, so a copied value does not open for another user) with a key the app keeps outside the database. **Back the key up separately**; losing it locks those people out until an admin resets their two-factor sign-in.
- Every app code and backup code works once. Backup codes have 80 bits and are stored as SHA-256. Wrong codes are limited to 5 per person in 15 minutes.
- Turning it off needs a code, not only a session.

## OAuth server

- Authorization code flow with PKCE (S256) only; no implicit or password grant. Codes work once for one minute; using one twice revokes what it gave.
- Access and refresh tokens are random (256 bits) and stored as SHA-256. Refresh tokens rotate; reusing one ends the whole grant. Client secrets are stored as SHA-256 too; wrong secrets are limited to 10 per client in 15 minutes.
- Tokens are bound to one resource (RFC 8707) and accepted only there. Return addresses must be registered (https, the own computer on any port, or private schemes); `iss` is sent with every answer (RFC 9207).
- Client documents (client ids that are https addresses) are fetched only from public addresses, without redirects, at most 5 KiB, within 5 seconds, so a client id cannot reach into the app's network.
- Names and logos of programs that describe or register themselves are not checked: the consent page should show the host of the client id and of the return address.
- Protected resource metadata (RFC 9728) only names the resource, this server and scopes; it holds nothing secret and allows CORS.
- Public endpoints (token, revoke, introspect, register) skip the origin check and allow CORS without credentials; they never use the session cookie.

## Requests from other sites

Changing requests to the endpoints (and changing requests with a session cookie through `Middleware`) are refused when the browser says they come from another origin (`Origin`, or `Sec-Fetch-Site: cross-site`). With `RequireHeader`, they also need a custom header that other sites cannot set. Your own changing endpoints outside `Middleware` can use `auth.CheckRequest(r)`.

## One-time tokens

Reset links carry 32 random bytes; only the SHA-256 is stored. They expire (1 hour), work exactly once even when used twice at the same moment, and a new link replaces the old one. Reset requests answer the same for unknown addresses and are limited to 3 per address and hour.

## Up to the app

- **Client address behind a proxy:** set `Config.ClientIP`. Without it, all clients behind the proxy share one attempt limit. Trust a forwarded header only from your proxy.
- **https:** use an `https` `BaseURL` in production; otherwise cookies are not `Secure`.
- **Content Security Policy and XSS:** a script injected into your pages can act as the signed-in person. The cookie is `HttpOnly`, so it cannot be read.
- **What people may do:** sesam only says who someone is.
- **Sending mail:** reset links are secrets; send them only to the user's address, and do not log them in production.
- **Cleaning up:** call `DeleteExpired` regularly.

## Known gaps

- E-mail addresses are not confirmed at sign-up yet; only a password reset marks them verified.
- No check of passwords against lists of leaked passwords.
