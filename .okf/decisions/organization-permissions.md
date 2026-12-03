---
type: Decision
title: "The organization plugin checks permissions"
description: "Inside organizations sesam decides what a member may do, with roles that grant permissions the app can extend; elsewhere the app still decides."
tags: [decision, organization, permissions, scope]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-03T12:00:00Z }
stale_after: 2027-03-01
status: draft
sources:
  - id: plugins-organization-access-go
    resource: https://github.com/ownlabs-dev/sesam/blob/main/plugins/organization/access.go
    title: "plugins/organization/access.go"
  - id: agents-md
    resource: https://github.com/ownlabs-dev/sesam/blob/main/AGENTS.md
    title: "AGENTS.md"
  - id: issue-17
    resource: https://github.com/ownlabs-dev/sesam/issues/17
    title: "feat(organization): organizations with members and roles, also nested"
---

# Decision

sesam answers "who is this?" and leaves "what may they do?" to the app.
The organization plugin is the exception: like Better Auth's, it ships an
access control system. A role grants `Permissions` (actions on resources);
the plugin checks its own actions (invite, change roles, remove, delete,
teams) and apps add their own resources to `Options.Roles` and ask
`HasPermission`.[^plugins-organization-access-go][^agents-md]

# Why

Managing members cannot be safe without knowing who may invite, promote or
remove whom; leaving even that to the app would make every app re-implement
the same checks and the escalation rule (nobody hands out a role with
permissions they lack). Once roles exist, letting the app attach its own
permissions to them is little extra code and saves a second role system in
the app. Roles from parent organizations apply below them, so a tenant of a
tenant is managed by the people above it.[^issue-17]

# Limits

Permissions are static configuration, not stored per organization; there
are no per-resource rules (e.g. "only own projects"). Apps that need more
keep using `Roles` as input to their own checks.
