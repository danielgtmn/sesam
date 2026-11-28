# Agent skills

Skills that every maintainer gets with the repository. Claude Code loads them
from here; other agents can read the `SKILL.md` files directly.

| Skill | What it does |
|---|---|
| `okf/` | Write, update and read the knowledge bundle in [`.okf/`](../../.okf/index.md) (Open Knowledge Format) |
| `okf-validate/` | Check the bundle: `uv run .claude/skills/okf-validate/scripts/okf_validate.py .okf --strict` (also `make okf`) |

## Where they come from

Copied from [scaccogatto/okf-skills](https://github.com/scaccogatto/okf-skills)
v0.6.0, MIT licensed (see `LICENSE` in each skill). The OKF v0.2 specification
in `okf/reference/SPEC.md` is Copyright Google LLC, Apache-2.0 (see
`okf/NOTICE` and `okf/reference/APACHE-2.0.txt`).

Changes made here:

- `validate` was renamed `okf-validate` (directory and `name:`), so that it
  does not take a generic name among the project's skills.
- References to the plugin commands `/okf:okf` and `/okf:validate` now name
  `/okf` and `/okf-validate`, and `../validate/` became `../okf-validate/`.
- The `visualize` skill was left out.

To update, copy the new version over these directories and apply the
changes above again.

The scripts need Python 3.11+ and PyYAML; `uv run` installs PyYAML on the fly.
