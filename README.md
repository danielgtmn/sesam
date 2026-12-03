<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/sesam-logo-light.svg">
  <source media="(prefers-color-scheme: light)" srcset="docs/images/sesam-logo-dark.svg">
  <img src="docs/images/sesam-logo-dark.svg" alt="sesam" height="56">
</picture>

# sesam

Authentication you embed in your Go app. Users, sign-in, sessions and
cookies, with each way of signing in as a plugin and the data in your own
database. Inspired by [Better Auth](https://www.better-auth.com), written
for Go.

```go
db, _ := sql.Open("sqlite", "app.db?_pragma=foreign_keys(1)&_pragma=busy_timeout(10000)&_txlock=immediate")
store, _ := sqlstore.New(db, sqlstore.SQLite) // github.com/ownlabs-dev/ablage

pw := password.New(password.Options{})
auth, err := sesam.New(sesam.Config{
    Store:   store,
    BaseURL: "https://app.example.com",
    Plugins: []sesam.Plugin{pw},
})
if err := auth.Migrate(ctx); err != nil { … }

mux.Handle("/api/auth/", auth.Handler())          // sign-up, sign-in, sign-out, sessions, reset
mux.Handle("/", auth.Middleware(app))             // finds the signed-in user

// in a handler
if cur, ok := sesam.FromContext(r.Context()); ok {
    fmt.Fprintf(w, "Hello %s", cur.User.Email)
}
```

## Status

**Early.** The core, the password plugin, two-factor sign-in, the OAuth server and organizations work and are tested on SQLite,
Postgres and memory. The API may still
change before 1.0. Passkeys and sign-in
with other services are planned (see the [roadmap](https://github.com/ownlabs-dev/sesam/wiki/Roadmap)).

## What you get

- **Users** with an e-mail address, a username, or both.
- **Sessions** in an HttpOnly cookie (`__Host-` on https). Only a hash of
  the token is stored. Sessions end after a time without use and after a
  maximum lifetime; people can list and end their sessions.
- **Password sign-in** with argon2id, the same error and the same time for
  unknown names and wrong passwords, attempt limits per name and per
  client that survive restarts, password change (ends other sessions) and
  reset by e-mail link (you send the mail).
- **Protection against other sites:** changing requests must come from your
  origin or ones you trust, optionally with a header of your choice.
- **Your database:** SQLite or Postgres through `database/sql`, with the
  driver you already use, via [ablage](https://github.com/ownlabs-dev/ablage).
  Tables are named `auth_users`, … and created by `Migrate`, which only
  ever adds. Or print the SQL with `DDL()` and run it with your own
  migrations.
- **Organizations** with members, roles that grant permissions (yours
  too), invitations by e-mail, teams, organizations inside organizations,
  and an active organization per session.
- **Plugins and hooks:** plugins declare their tables and add endpoints;
  hooks let the app react to or refuse sign-ups, sign-ins and deletions.

## Packages

| Package | What it is |
|---|---|
| `github.com/ownlabs-dev/sesam/v2` | the core |
| `…/v2/plugins/password` | e-mail or username and password |
| `…/v2/plugins/twofactor` | second step at sign-in: authenticator app codes and backup codes |
| `…/v2/plugins/oauthserver` | OAuth 2.1 server: other programs get access on behalf of a person; sign-in for MCP servers |
| `…/v2/plugins/organization` | organizations: members, roles and permissions, invitations, teams, nesting |
| `github.com/ownlabs-dev/ablage/sqlstore` | SQLite and Postgres |
| `github.com/ownlabs-dev/ablage/memstore` | in memory, for tests |

Coming from v1: see [Upgrading to v2](https://github.com/ownlabs-dev/sesam/wiki/Upgrading-to-v2);
databases created by v1 keep working.

## Documentation

The [wiki](https://github.com/ownlabs-dev/sesam/wiki): getting started,
configuration, the endpoints, databases, writing plugins, security.

## Development

```sh
make test            # memory and SQLite
make postgres        # Postgres in Docker
make test-postgres   # all databases
```

See [AGENTS.md](AGENTS.md) and [CONTRIBUTING.md](CONTRIBUTING.md).

## License

[Apache-2.0](LICENSE).
