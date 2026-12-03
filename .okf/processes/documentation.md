---
type: Playbook
title: "Documentation"
description: "User docs live in wiki/ and are copied to the GitHub wiki; README and wiki change in the same PR as the behaviour."
tags: [process, docs]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-03T12:00:00Z }
stale_after: 2027-02-28
sources:
  - id: agents-md
    resource: https://github.com/ownlabs-dev/sesam/blob/main/AGENTS.md
    title: "AGENTS.md"
  - id: github-workflows-wiki-yml
    resource: https://github.com/ownlabs-dev/sesam/blob/main/.github/workflows/wiki.yml
    title: "wiki workflow"
---

# Where

`wiki/` (Home, Getting-Started, Configuration, HTTP-API, Databases, Password,
Two-Factor, Security, Writing-Plugins, Upgrading-to-v2, Architecture,
Development, Roadmap) is the source; `wiki.yml` copies it to the GitHub wiki.
Edit it in the repo, never on GitHub.[^agents-md]

This OKF bundle (`.okf/`) is for agents and maintainers: why things are the
way they are. It points to the wiki rather than repeating it.
Maintain it with the skills in `.claude/skills/` (`okf`, `okf-validate`) and
check it with `make okf` before committing. The repository is public, so it
only holds what public commits, pull requests, issues or files back.

# Style

Every exported symbol has an English doc comment. Texts for people describe
the effect, never the technology ([sesam.Error](/concepts/error.md)).

[^agents-md]: AGENTS.md
