---
type: Decision
title: "Same answer and same time for unknown names and wrong passwords"
description: "Sign-in must not reveal whether an account exists, neither by message nor by timing."
tags: [decision, security, password]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-03T12:00:00Z }
stale_after: 2027-02-28
sources:
  - id: agents-md
    resource: https://github.com/ownlabs-dev/sesam/blob/main/AGENTS.md
    title: "AGENTS.md"
  - id: readme-md
    resource: https://github.com/ownlabs-dev/sesam/blob/main/README.md
    title: "README"
---

# Decision

Commit `578feee`: an unknown name and a wrong password produce the same
response in the same time (the hash work is done either way). Error messages
never reveal whether an account exists.[^agents-md]

# Why

Otherwise attackers can find out which addresses have accounts. Do not "fix"
this by answering unknown names faster.[^readme-md]

[^agents-md]: AGENTS.md
[^readme-md]: README
