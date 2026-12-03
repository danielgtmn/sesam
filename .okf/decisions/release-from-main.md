---
type: Decision
title: "Release by hand from main"
description: "Releases are started manually on main; the version comes from the Conventional Commits since the last tag."
tags: [decision, release, ci]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-03T12:00:00Z }
stale_after: 2027-02-28
sources:
  - id: github-workflows-release-yml
    resource: https://github.com/ownlabs-dev/sesam/blob/main/.github/workflows/release.yml
    title: "release workflow"
  - id: c-957eaed
    resource: https://github.com/ownlabs-dev/sesam/commit/957eaed
    title: "ci: release by hand from main instead of a release branch"
---

# Decision

Commit `957eaed` (PR #28, 2026-11-28):[^c-957eaed] `gh workflow run release.yml --ref main`.
The tag job computes the next version (`fix` patch, `feat` minor, `!` major),
tags main's head and publishes a GitHub release. There is no release
branch.[^github-workflows-release-yml]

# Why

Only main passes the required checks, so only main may be tagged. A
published version can never be changed or deleted (the Go module proxy keeps
it), so releases are started on purpose rather than on every merge.[^github-workflows-release-yml]
The earlier guard, releasing only from a `release` branch (commit `d24f3da`),
needed an extra PR per release.

Supersedes: releases from the `release` branch. See
[release process](/processes/release.md).

[^github-workflows-release-yml]: release workflow
[^c-957eaed]: ci: release by hand from main instead of a release branch
