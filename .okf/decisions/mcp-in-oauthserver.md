---
type: Decision
title: "MCP support lives in the OAuth server plugin"
description: "Protected resource metadata and the MCP challenge are part of plugins/oauthserver instead of a separate plugins/mcp."
tags: [decision, architecture, oauth, mcp]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-03T12:00:00Z }
stale_after: 2027-02-28
sources:
  - id: issue-31
    resource: https://github.com/ownlabs-dev/sesam/issues/31
    title: "feat(mcp): sign-in for MCP servers"
  - id: c-db6959d
    resource: https://github.com/ownlabs-dev/sesam/commit/db6959d
    title: "feat(oauthserver): sign-in for MCP servers"
---

# Decision

Issue #31 planned `plugins/mcp`. It was built into `plugins/oauthserver`
instead: `ResourceMetadata`, `ResourceMetadataPath`, and `Protect` naming the
resource metadata in its challenge by default.[^issue-31]

# Why

A separate plugin would have imported `oauthserver`, which
[plugins depend inward](/decisions/plugins-depend-inward.md) forbids. The MCP
part is small (RFC 9728 metadata plus the challenge), and the MCP-friendly
defaults (Client ID Metadata Documents on, dynamic registration opt-in,
`iss`) were already in the OAuth server. Better Auth also makes its MCP
plugin the OAuth provider itself.[^c-db6959d]

[^issue-31]: issue #31 and the comment on its changed scope
[^c-db6959d]: feat(oauthserver): sign-in for MCP servers
