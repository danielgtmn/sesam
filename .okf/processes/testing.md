---
type: Playbook
title: "Testing"
description: "How sesam is tested: make test, Postgres in Docker, real HTTP clients, v1compat, and the end-to-end rule."
tags: [process, testing]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-03T12:00:00Z }
stale_after: 2027-02-28
sources:
  - id: makefile
    resource: https://github.com/ownlabs-dev/sesam/blob/main/Makefile
    title: "Makefile"
  - id: agents-md
    resource: https://github.com/ownlabs-dev/sesam/blob/main/AGENTS.md
    title: "AGENTS.md"
  - id: plugins-password-http_test-go
    resource: https://github.com/ownlabs-dev/sesam/blob/main/plugins/password/http_test.go
    title: "plugins/password/http_test.go"
---

# Commands

    make test            # go vet + go test -race (memory, SQLite; Postgres skips), also v1compat
    make postgres        # throwaway Postgres 18 in Docker on port 55432
    make test-postgres   # everything, including Postgres
    make postgres-stop
    make lint            # shellcheck, script tests, actionlint

Postgres tests need `SESAM_TEST_POSTGRES` (a DSN); each test gets its own
schema, dropped afterwards. CI fails if they skip.[^agents-md]

# What a change ships with

- New storage behaviour: a test in ablage's `storetest`.
- New endpoints: a test with a real HTTP client and cookie jar, table-driven
  over memory, SQLite and Postgres.[^plugins-password-http_test-go]
- Changes to how an app uses sesam: run [examples/basic](/components/example-basic.md)
  and go through the flow with curl or a browser.
- Old databases: [v1compat](/components/v1compat.md).

If something could not be tested end to end, say so explicitly.

# Gotcha

`memstore` needs `Migrate` before use like any store; tests call it.

[^agents-md]: AGENTS.md
[^plugins-password-http_test-go]: plugins/password/http_test.go
