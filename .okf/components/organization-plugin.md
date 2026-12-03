---
type: Go Package
title: "Organization plugin"
description: "Organizations with members, roles that grant permissions, invitations by e-mail, teams, nesting and an active organization per session."
resource: https://github.com/ownlabs-dev/sesam/blob/main/plugins/organization
tags: [component, plugin, organization, permissions]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-03T12:00:00Z }
stale_after: 2027-03-01
status: draft
sources:
  - id: plugins-organization-organization-go
    resource: https://github.com/ownlabs-dev/sesam/blob/main/plugins/organization/organization.go
    title: "plugins/organization/organization.go"
  - id: plugins-organization-access-go
    resource: https://github.com/ownlabs-dev/sesam/blob/main/plugins/organization/access.go
    title: "plugins/organization/access.go"
  - id: wiki-organizations-md
    resource: https://github.com/ownlabs-dev/sesam/blob/main/wiki/Organizations.md
    title: "wiki: Organizations"
  - id: issue-17
    resource: https://github.com/ownlabs-dev/sesam/issues/17
    title: "feat(organization): organizations with members and roles, also nested"
---

# Responsibility

`organization.New(Options{…})` adds organizations to an app, modelled on
Better Auth's organization plugin: members with roles, invitations by
e-mail, teams, the active organization of a session, and an access control
system where roles grant permissions (actions on resources). It also nests
organizations, which Better Auth does not.[^issue-17][^wiki-organizations-md]

# How it works

- **Tables** `auth_organization_organizations` (unique slug, optional
  `parent_id` that restricts deletes), `_members` (roles as a sorted,
  comma-separated list; unique per organization and user), `_invitations`
  (token stored as SHA-256), `_teams`, `_team_members` and `_active`
  (one row per session, cascading with the session, user and organization).
  References to users cascade.[^plugins-organization-organization-go]
- **Actors:** every changing method takes `As(userID)` or `System`.
  Non-members get `organization_not_found` (same as a missing
  organization), members without the permission `organization_forbidden`.
- **Permissions:** `Options.Roles` maps a role to `Permissions`
  (`resource -> actions`); `DefaultRoles()` covers the plugin's own
  resources `organization`, `member`, `invitation`, `team`. Effective roles
  are those of the direct membership plus memberships in all ancestors.
  Granting, taking or changing a role needs every permission of that role
  (no escalation).[^plugins-organization-access-go]
- **Invariants:** every organization keeps a member with `CreatorRole`
  (`last_owner`); changes to members run in a transaction that first
  updates the organization row, which serializes them per organization on
  Postgres.
- **Invitations:** accepted by token (from the e-mail, proves the mailbox)
  or by id, which needs a confirmed address. Either way the signed-in
  address must match.
- **Hooks** run outside transactions so they may use the store.

# Related

- [Organization permissions decision](/decisions/organization-permissions.md)
- [Plugin](/concepts/plugin.md), [the app sends mail](/decisions/app-sends-mail.md)

[^plugins-organization-organization-go]: plugins/organization/organization.go
[^plugins-organization-access-go]: plugins/organization/access.go
[^wiki-organizations-md]: wiki: Organizations
[^issue-17]: Issue #17
