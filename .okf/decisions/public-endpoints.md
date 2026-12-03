---
type: Decision
title: "Public endpoints skip the origin check and allow CORS"
description: "Router.HandlePublic registers endpoints any site may call, without cookies; used for OAuth token, revocation, introspection and registration."
tags: [decision, security, http, oauth]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-03T12:00:00Z }
stale_after: 2027-02-28
sources:
  - id: http-go
    resource: https://github.com/ownlabs-dev/sesam/blob/main/http.go
    title: "http.go"
  - id: c-4a514e5
    resource: https://github.com/ownlabs-dev/sesam/commit/4a514e5
    title: "feat(oauthserver): sesam as an OAuth 2.1 server"
---

# Decision

`Handler` normally refuses changing requests from untrusted origins.
Endpoints registered with `Router.HandlePublic` skip that check, answer
CORS preflights, and send `Access-Control-Allow-Origin: *` without
credentials (`sesam.AllowAnyOrigin`). They must never act on the session
cookie: they authenticate the caller from the request (client secret, code,
token).[^http-go]

# Why

OAuth programs call the token endpoint from anywhere, including browser
pages of other origins (e.g. MCP inspectors). The origin check protects
cookie-based requests; without cookies it protects nothing, so these
endpoints are opened explicitly, per path, instead of loosening the check
for all.[^c-4a514e5]

[^http-go]: http.go
[^c-4a514e5]: feat(oauthserver): sesam as an OAuth 2.1 server
