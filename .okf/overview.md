---
type: Project
title: "sesam (go-idp)"
description: "Authentication embedded in a Go app: a small core plus one plugin per way of signing in, with the data in the app's own database."
resource: https://github.com/ownlabs-dev/sesam
tags: [overview, auth, go]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-03T12:00:00Z }
stale_after: 2027-02-28
sources:
  - id: readme-md
    resource: https://github.com/ownlabs-dev/sesam/blob/main/README.md
    title: "README"
  - id: agents-md
    resource: https://github.com/ownlabs-dev/sesam/blob/main/AGENTS.md
    title: "AGENTS.md"
---

# Overview

sesam answers "who is this?" for a Go app; what a person may do is left to
the app, except inside organizations ([decision](/decisions/organization-permissions.md)). It follows the idea of Better Auth: a small core (users, sessions,
cookies, attempt limits, one-time tokens, hooks, HTTP endpoints), every way
of signing in as a plugin, and all data stored in the app's database through
[ablage](https://github.com/ownlabs-dev/ablage).[^readme-md] The repository is
called `go-idp`; the module is `github.com/ownlabs-dev/sesam/v2`.[^agents-md]

The first app using it is gpanel ([ownpanel](https://github.com/danielgtmn/ownpanel)),
see [gpanel adoption](/initiatives/gpanel-adoption.md).

# Facts

| | |
|---|---|
| Module | `github.com/ownlabs-dev/sesam/v2` (Go 1.26) |
| License | Apache-2.0 |
| Status | early, API may change; core, password and two-factor work on SQLite, Postgres and memory |
| Latest release | v2.0.0 (storage on ablage); two-factor merged after it (PR #29) |
| Databases | SQLite, Postgres via `database/sql`; memory for tests |

# Map of the bundle

- Parts of the code: [components](/components/), starting with the [core](/components/core.md).
- Vocabulary: [concepts](/concepts/), e.g. [Session](/concepts/session.md), [Hooks](/concepts/hooks.md).
- Why things are the way they are: [decisions](/decisions/).
- How work is done: [processes](/processes/) (testing, releases, commits, docs).
- What is done and what comes next: [initiatives](/initiatives/), [roadmap](/initiatives/roadmap.md).

# Quick start

    store, _ := sqlstore.New(db, sqlstore.SQLite)       // github.com/ownlabs-dev/ablage
    auth, _ := sesam.New(sesam.Config{Store: store, BaseURL: "https://app.example.com",
        Plugins: []sesam.Plugin{password.New(password.Options{})}})
    _ = auth.Migrate(ctx)
    mux.Handle("/api/auth/", auth.Handler())
    mux.Handle("/", auth.Middleware(app))

[^readme-md]: README
[^agents-md]: AGENTS.md
