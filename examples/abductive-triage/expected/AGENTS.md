# abductive-triage — Agent Instructions

Structured diagnostic reasoning for AI agents: a methodology document, a
generator skill, reusable investigation templates, and worked examples. This
file routes work to bounded ownership contexts under `.subagents/`.

## How to use this file

1. Read this file.
2. Identify the task domain.
3. Load the matching context inline for focused work.
4. Spawn a context-scoped subagent for complex or independent work.
5. For cross-domain work, select one primary owner and applicable overlays.
6. Merge and verify all returned work in the orchestrating session.

The files under `.subagents/` are **context modules**, not necessarily native
custom-agent definitions. Ownership is a coordination boundary, not filesystem
or tool authorization. A harness may spawn a native subagent when available; a
harness without subagents loads the same context inline. Rules in this file
always apply and cannot be relaxed by domain contexts. One path has exactly
one primary owner but may have multiple policy overlays.

## Universal rules

- Preserve the two-tier structure everywhere: coordinate resolution gates deep investigation.
- Status-action tables, never prose, for conditional logic in any authored file.
- Changes to reasoning semantics land in the methodology first, then propagate outward.

## Context routing

| You're working on… | Load this context | Owns |
| ------------------ | ----------------- | ---- |
| The reasoning loop, evidence hierarchy, tiers, or skill entry point | [Methodology](.subagents/AGENTS-METHODOLOGY.md) | `SKILL.md`, `THE_METHODOLOGY.md`, `LANDSCAPE.md` |
| Reusable investigation workflow skeletons | [Templates](.subagents/AGENTS-TEMPLATES.md) | `templates/**` |
| Worked investigation examples | [Examples](.subagents/AGENTS-EXAMPLES.md) | `examples/**` |
| README, licensing, contribution surfaces | [Repository quality](.subagents/AGENTS-QUALITY.md) | `README.md`, `LICENSE` |

## Policy overlays

| Concern | Add this context | Applies when |
| ------- | ---------------- | ------------ |
| Evidence integrity | [Evidence integrity](.subagents/AGENTS-EVIDENCE-INTEGRITY.md) | A change touches evidence labels, the coordinate gate, or investigation artifacts |

## Execution

| Task shape                             | Action                                 |
| -------------------------------------- | -------------------------------------- |
| One domain, narrow change              | Load inline                            |
| One domain, noisy investigation        | Spawn one scoped subagent              |
| Multiple independent domains           | Spawn one per domain                   |
| Multiple domains editing the same file | Keep one writer; use others for review |
| Harness has no subagent support        | Load contexts sequentially             |
| Route remains ambiguous                | Inspect minimally, then ask            |

## Context index

The full index with descriptions lives at
[.subagents/README.md](.subagents/README.md). Route cases used by CI live at
[.subagents/route-cases.json](.subagents/route-cases.json).
