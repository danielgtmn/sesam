---
type: Initiative
title: "gpanel signs in through sesam"
description: "gpanel, the first app, moved its sign-in to sesam; it drove several sesam changes and runs on sesam v2."
tags: [initiative, gpanel]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-03T12:00:00Z }
stale_after: 2027-02-28
sources:
  - id: agents-md
    resource: https://github.com/ownlabs-dev/sesam/blob/main/AGENTS.md
    title: "AGENTS.md"
  - id: c-0c80cd9
    resource: https://github.com/ownlabs-dev/sesam/commit/0c80cd9
    title: "feat(password)!: VerifyPassword, ResetPassword returns the user, fair client limit"
  - id: wiki-roadmap-md
    resource: https://github.com/ownlabs-dev/sesam/blob/main/wiki/Roadmap.md
    title: "wiki: Roadmap"
---

# What sesam changed for it

- argon2id in gpanel's format, so its hashes keep verifying ([argon](/components/argon.md)).
- `Auth.UndoLimit`, `VerifyPassword`, `ResetPassword` returning the user
  ([decision](/decisions/successful-sign-in-not-counted.md)).[^c-0c80cd9]
- `Config.SendEmail` ([decision](/decisions/app-sends-mail.md)).
- `Auth.ImportSession` to carry over existing sessions; their IDs only need
  to be non-empty, since the IDs of an app's old sessions have no fixed format.

# State

Done: ownpanel#81 moved gpanel to sesam.[^wiki-roadmap-md] Next from gpanel's side: access tokens (#14) so its `op_…`
tokens can move too ([roadmap](/initiatives/roadmap.md)).

gpanel's own code is out of scope here; see the ownpanel repository.

[^c-0c80cd9]: feat(password)!: VerifyPassword, ResetPassword returns the user, fair client limit
[^wiki-roadmap-md]: wiki: Roadmap
