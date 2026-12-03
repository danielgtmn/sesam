---
type: Decision
title: "The app sends mail, sesam never does"
description: "sesam composes mails but the host app delivers them through Config.SendEmail; no built-in SMTP."
tags: [decision, mail, config]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-03T12:00:00Z }
stale_after: 2027-02-28
sources:
  - id: email-go
    resource: https://github.com/ownlabs-dev/sesam/blob/main/email.go
    title: "email.go"
  - id: c-5876ac7
    resource: https://github.com/ownlabs-dev/sesam/commit/5876ac7
    title: "feat: let the app deliver mail through Config.SendEmail"
---

# Decision

Commit `5876ac7`: the app passes `Config.SendEmail`; plugins compose the
content (the password plugin's reset mail, English text and HTML, replaceable
with `ResetEmail`). Reset is offered only when mail can be sent.
`password.Options.Mailer` still works but is deprecated.[^c-5876ac7]

# Why

The app already delivers mail with whatever it uses; sesam stays out of SMTP
and provider settings and only writes the mails.

[^c-5876ac7]: feat: let the app deliver mail through Config.SendEmail
