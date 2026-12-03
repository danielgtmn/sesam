---
type: Example App
title: "examples/basic"
description: "A minimal runnable app with SQLite used to try sesam and to test flows end to end with curl."
resource: https://github.com/ownlabs-dev/sesam/blob/main/examples/basic/main.go
tags: [component, example]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-03T12:00:00Z }
stale_after: 2027-02-28
sources:
  - id: examples-basic-main-go
    resource: https://github.com/ownlabs-dev/sesam/blob/main/examples/basic/main.go
    title: "examples/basic/main.go"
  - id: agents-md
    resource: https://github.com/ownlabs-dev/sesam/blob/main/AGENTS.md
    title: "AGENTS.md"
---

# Use

`go run ./examples/basic`; the comment at the top of the file shows the curl
steps. The only place outside tests where a database driver is allowed
([dependency policy](/decisions/dependency-policy.md)).

The end-to-end check for changes that affect how an app uses sesam: run
it and go through the flow with curl or a browser, including the two-factor
and OAuth steps listed at the top of the file (it registers the
[OAuth server](/components/oauthserver-plugin.md) and protects
`GET /api/projects`).[^agents-md] See [testing](/processes/testing.md).

[^agents-md]: AGENTS.md
