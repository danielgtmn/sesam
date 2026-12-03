---
type: Playbook
title: "Releasing"
description: "Steps to publish a sesam version from main and what to check first."
tags: [process, release]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-03T12:00:00Z }
stale_after: 2027-02-28
sources:
  - id: github-workflows-release-yml
    resource: https://github.com/ownlabs-dev/sesam/blob/main/.github/workflows/release.yml
    title: "release workflow"
  - id: agents-md
    resource: https://github.com/ownlabs-dev/sesam/blob/main/AGENTS.md
    title: "AGENTS.md"
---

# Steps

1. Make sure `main` holds what should ship and its checks are green.
2. If a commit since the last tag has `!`, confirm the module path already
   carries the next `/vN` ([decision](/decisions/major-version-module-path.md)).
3. `gh workflow run release.yml --ref main`.
4. Apps update with `go get github.com/ownlabs-dev/sesam/v2@vX.Y.Z`.

If the release job fails after the tag was pushed, use "Re-run failed jobs";
the tag job finds the tag already there.[^github-workflows-release-yml]

Release on purpose, not on every merge: a pushed version is permanent.
Background: [release from main](/decisions/release-from-main.md).

[^github-workflows-release-yml]: release workflow
