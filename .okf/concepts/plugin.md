---
type: Domain Concept
title: "Plugin"
description: "A way of signing in (or other feature) attached to the core: ID, Init, optionally Routes."
tags: [concept, core, extension]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-03T12:00:00Z }
stale_after: 2027-02-28
sources:
  - id: plugin-go
    resource: https://github.com/ownlabs-dev/sesam/blob/main/plugin.go
    title: "plugin.go"
  - id: wiki-writing-plugins-md
    resource: https://github.com/ownlabs-dev/sesam/blob/main/wiki/Writing-Plugins.md
    title: "wiki: Writing Plugins"
---

# Contract

    type Plugin interface { ID() string; Init(*Auth) error }
    type RoutesPlugin interface { Plugin; Routes(*Router) }

In `Init` a plugin declares its tables on `Auth.Store()` as ablage
repositories named `auth_<plugin>_…` with references to users that
`cascade`, and registers [hooks](/concepts/hooks.md). It writes no SQL and
cannot add fields to sesam's own tables. Its `Options` has a usable zero
value; defaults are set in `New`.[^wiki-writing-plugins-md]

Optional extras: `ExpiringPlugin` (a `DeleteExpired(ctx)` method that
`Auth.DeleteExpired` calls) and, in `Routes`, `Router.HandlePublic` for
endpoints any site may call ([public endpoints](/decisions/public-endpoints.md)).[^plugin-go]

Existing: [password](/components/password-plugin.md),
[two-factor](/components/twofactor-plugin.md),
[OAuth server](/components/oauthserver-plugin.md). Rules:
[plugins depend inward](/decisions/plugins-depend-inward.md).

[^wiki-writing-plugins-md]: wiki: Writing Plugins
[^plugin-go]: plugin.go
