---
type: Go Package
title: "internal/argon"
description: "argon2id password hashing in the same encoded format as gpanel, 64 MiB per hash, concurrency bounded by Slots."
resource: https://github.com/ownlabs-dev/sesam/blob/main/internal/argon/argon.go
tags: [component, security, password]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-04T12:00:00Z }
stale_after: 2027-02-28
sources:
  - id: internal-argon-argon-go
    resource: https://github.com/ownlabs-dev/sesam/blob/main/internal/argon/argon.go
    title: "internal/argon/argon.go"
  - id: agents-md
    resource: https://github.com/ownlabs-dev/sesam/blob/main/AGENTS.md
    title: "AGENTS.md"
---

# Responsibility

Hashes and verifies passwords for the [password plugin](/components/password-plugin.md).
Each hash takes 64 MiB; `Slots` bounds concurrent hashing in one process.[^internal-argon-argon-go]

# Cheap hashes in test binaries

When `testing.Testing()` is true (binaries built by `go test`, including the
tests of apps that import sesam), new hashes use `m=8,t=1,p=1`, the smallest
parameters `Verify` accepts. Under the race detector one hash with the
production parameters takes seconds, which made password tests in sesam and
its apps slow. Binaries built with `go build` never take that branch;
`Verify` still reads the parameters from the stored hash, and its bounds are
unchanged. `newCost` returns the parameters for a given flag, so the
production choice stays tested.[^internal-argon-argon-go]

# Why gpanel's format

gpanel was the first app on sesam; keeping its encoded argon2id format means
its existing hashes keep verifying after the switch.[^agents-md] See
[gpanel adoption](/initiatives/gpanel-adoption.md).

Not public API (`internal/`).

[^internal-argon-argon-go]: internal/argon/argon.go
[^agents-md]: AGENTS.md
