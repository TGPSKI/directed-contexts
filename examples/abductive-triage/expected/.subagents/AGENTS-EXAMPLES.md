---
name: examples
kind: domain
description: Worked investigation examples under examples/.
---

# Examples

## Scope

Completed, end-to-end investigation walkthroughs (hidden pipeline race,
supply-chain IOC, vault path confusion). Each example instantiates a template
against a realistic incident and shows the artifacts a real investigation
would produce.

## Load or spawn

| Task shape                                | Mode                                   |
| ----------------------------------------- | -------------------------------------- |
| Fixing or extending one example           | Load this file inline                  |
| Authoring a new example end-to-end        | Spawn one subagent scoped by this file |
| Re-verifying all examples after a methodology change | Spawn one reviewer per example; orchestrator aggregates |

## Owned paths

- `examples/**` — one directory per worked investigation, each with an `investigate/` skill and reference artifacts

## Exclusions

- `templates/**` — owned by [Templates](AGENTS-TEMPLATES.md); an example *uses* a template, never modifies one
- `SKILL.md`, `THE_METHODOLOGY.md` — owned by [Methodology](AGENTS-METHODOLOGY.md)

## Architecture and invariants

Each example directory contains an `investigate/SKILL.md` (the scoped
investigation entry point) and supporting reference files. Examples are
frozen narratives: they demonstrate the methodology at a point in time and
are updated only to track methodology/template changes or fix factual errors.

Invariants that must stay true:

- Every example walks Tier 1 before Tier 2, visibly.
- Every claim in an example carries an evidence label, and at least one
  example demonstrates a SOCIAL claim being overturned by a ground-truth check.
- New examples cover a failure class not already demonstrated.

## Common mistakes

| Mistake | Correction |
| ------- | ---------- |
| Adding an example that skips coordinate resolution "because the bug is obvious" | The gate is the point; show it resolving quickly instead |
| Copying a template into the example and editing it out of sync | Reference the template version used; keep structural changes in `templates/**` |
| Inventing evidence labels or tiers for narrative flair | Use only vocabulary defined in root `SKILL.md` |

## Verification

- [ ] Each changed example still contains an `investigate/SKILL.md` entry point
- [ ] Evidence labels used in changed files all exist in root `SKILL.md`
- [ ] The example's final artifact matches the structure its template prescribes

## Adjacent contexts

- [Templates](AGENTS-TEMPLATES.md) — structure changes flow from there into examples
- [Methodology](AGENTS-METHODOLOGY.md) — label/tier semantics flow from there; re-verify examples after changes

---

Last reviewed: 2026-07-11
