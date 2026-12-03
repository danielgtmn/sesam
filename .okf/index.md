---
okf_version: "0.2"
---

# sesam knowledge bundle

Knowledge about sesam for maintainers and coding agents: what the parts are,
why they are built this way, and how work is done. User documentation lives
in [`wiki/`](https://github.com/ownlabs-dev/sesam/tree/main/wiki); rules for
agents in [AGENTS.md](https://github.com/ownlabs-dev/sesam/blob/main/AGENTS.md).

# Start here

* [sesam (go-idp)](overview.md) - Authentication embedded in a Go app: a small core plus one plugin per way of signing in, with the data in the app's own database.

# Sections

* [Components](components/) - the core, the plugins, storage, test and example modules
* [Concepts](concepts/) - users, sessions, accounts, verifications, attempt limits, hooks, errors, plugins
* [Decisions](decisions/) - why things are the way they are, with the commits that made them
* [Processes](processes/) - testing, releasing, commits and pull requests, documentation
* [Initiatives](initiatives/) - roadmap, two-factor, gpanel's move to sesam
