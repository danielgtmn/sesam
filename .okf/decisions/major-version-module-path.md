---
type: Decision
title: "A breaking release changes the module path"
description: "A commit with ! tags a new major version, so the same PR must move the module path to the next /vN."
tags: [decision, release, go-modules, breaking]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-03T12:00:00Z }
stale_after: 2027-02-28
sources:
  - id: agents-md
    resource: https://github.com/ownlabs-dev/sesam/blob/main/AGENTS.md
    title: "AGENTS.md"
  - id: github-workflows-release-yml
    resource: https://github.com/ownlabs-dev/sesam/blob/main/.github/workflows/release.yml
    title: "release workflow"
---

# Decision

The module path is `github.com/ownlabs-dev/sesam/v2`. A breaking release
(`!`) that would tag v3 must change the path to `/v3` in the same PR.
[^agents-md]

# Why

The release workflow computes a major bump from `!`, and Go cannot import a
v2+ tag whose module path lacks the matching `/vN`.[^github-workflows-release-yml]

See [release process](/processes/release.md).

[^agents-md]: AGENTS.md
[^github-workflows-release-yml]: release workflow
