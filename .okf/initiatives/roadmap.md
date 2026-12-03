---
type: Roadmap
title: "Roadmap"
description: "What is done, what comes next (#9, #12, #14) and what comes later, as of 2026-11-28 (v2.3.0)."
tags: [initiative, roadmap]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-03T12:00:00Z }
stale_after: 2027-02-28
sources:
  - id: wiki-roadmap-md
    resource: https://github.com/ownlabs-dev/sesam/blob/main/wiki/Roadmap.md
    title: "wiki: Roadmap"
---

# Done

- Core; storage on ablage with 1.x databases carried over (v2)
- [Password plugin](/components/password-plugin.md)
- [Two-factor](/initiatives/twofactor.md) (#13, v2.1.0)
- [OAuth 2.1 server](/components/oauthserver-plugin.md) (#30, v2.2.0) with sign-in for MCP servers (#31, v2.3.0)
- [Organizations](/components/organization-plugin.md) (#17), not released yet
- [gpanel signs in through sesam](/initiatives/gpanel-adoption.md) (ownpanel#81)

# Next

1. Attempt limit per account that strangers cannot use to lock someone out (#9)
2. E-mail confirmation at sign-up and on change (#12)
3. Access tokens, `plugins/apitoken` (#14), so gpanel's `op_…` tokens can move

# Later

Passkeys (`plugins/passkey`), sign-in with other services (`plugins/oauth`
with `providers/google`, `providers/microsoft`, `providers/github`),
sign-in by e-mail code or
link, a JavaScript client and UI, MySQL (a store in ablage), OpenID Connect
on top of the OAuth server.[^wiki-roadmap-md]

The source of truth is `wiki/Roadmap.md`; update both together.

[^wiki-roadmap-md]: wiki: Roadmap
