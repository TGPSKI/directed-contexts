---
name: quality
kind: domain
description: Reader-facing repository surfaces - README and licensing.
---

# Repository quality

## Scope

The surfaces a newcomer meets before loading any skill: the README's pitch,
quickstart, and navigation, plus licensing. This context owns presentation,
not substance — reasoning content lives with
[Methodology](AGENTS-METHODOLOGY.md).

## Load or spawn

| Task shape                          | Mode                  |
| ----------------------------------- | --------------------- |
| README or licensing edits           | Load this file inline |
| Repo-wide presentation overhaul     | Spawn one subagent scoped by this file |

## Owned paths

- `README.md` — project pitch, quickstart, navigation
- `LICENSE` — GPL-3.0 license text

## Exclusions

- `SKILL.md` — owned by [Methodology](AGENTS-METHODOLOGY.md) even though it is also reader-facing
- `AGENTS.md` and `.subagents/**` — the context set itself; maintained via the directed-contexts lifecycle, not owned by any domain

## Architecture and invariants

The README summarizes; it never redefines. Every methodology claim in the
README must be a faithful compression of `SKILL.md` or `THE_METHODOLOGY.md`.

Invariants that must stay true:

- Quickstart instructions work from a fresh clone.
- The license remains GPL-3.0; dependent text (badges, notices) stays consistent with it.
- README links resolve to files that exist in the tree.

## Common mistakes

| Mistake | Correction |
| ------- | ---------- |
| Restating the evidence hierarchy in the README with drifted wording | Link to `SKILL.md`; summarize in one sentence at most |
| Documenting aspirational features | The README describes what the tree contains today |

## Verification

- [ ] Every relative link in `README.md` resolves to an existing file
- [ ] Quickstart steps reference only files present in the tree

## Adjacent contexts

- [Methodology](AGENTS-METHODOLOGY.md) — source of truth for any methodology claim the README makes

---

Last reviewed: 2026-07-11
