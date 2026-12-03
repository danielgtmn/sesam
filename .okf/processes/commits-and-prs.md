---
type: Playbook
title: "Commits and pull requests"
description: "Conventional Commits on main and in PR titles, protected main merged with merge commits, required checks go, lint, commits."
tags: [process, git]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-03T12:00:00Z }
stale_after: 2027-02-28
sources:
  - id: agents-md
    resource: https://github.com/ownlabs-dev/sesam/blob/main/AGENTS.md
    title: "AGENTS.md"
  - id: scripts-commit-type-sh
    resource: https://github.com/ownlabs-dev/sesam/blob/main/scripts/commit-type.sh
    title: "scripts/commit-type.sh"
  - id: c-0c80cd9
    resource: https://github.com/ownlabs-dev/sesam/commit/0c80cd9
    title: "feat(password)!: VerifyPassword, ResetPassword returns the user, fair client limit"
---

# Rules

- `main` is protected: pull requests only, merged with a merge commit.
  Required checks: `go`, `lint`, `commits`. CI skips jobs whose files did not
  change.
- Conventional Commits for every commit on main and every PR title: `feat`,
  `fix`, `perf`, `docs`, `chore`, `ci`, `refactor`, `test`, `build`, optional
  scope and `!`. Checked by `scripts/commit-type.sh` (with its own test).
  [^agents-md]
- Commit bodies close issues (`Closes #N`) and spell out breaking changes in
  a `BREAKING CHANGE:` footer with the new signature.[^c-0c80cd9]
- Docs change in the same PR as the behaviour ([documentation](/processes/documentation.md)).

[^agents-md]: AGENTS.md
[^c-0c80cd9]: feat(password)!: VerifyPassword, ResetPassword returns the user, fair client limit
