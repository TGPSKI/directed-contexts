---
name: templates
kind: domain
description: Reusable investigation workflow skeletons under templates/.
---

# Templates

## Scope

The starting skeletons users copy to run investigations: the single-incident
template and the multi-phase investigation router. Templates operationalize
the methodology for a session; they add workflow structure, never new
reasoning semantics.

## Load or spawn

| Task shape                                  | Mode                                   |
| ------------------------------------------- | -------------------------------------- |
| Editing one template section                | Load this file inline                  |
| Adding a phase or restructuring the router  | Spawn one subagent scoped by this file |
| Reacting to a methodology semantics change  | [Methodology](AGENTS-METHODOLOGY.md) is primary; this context implements the propagation |

## Owned paths

- `templates/**` — single-incident template and the multi-phase investigation router with its phase files

## Exclusions

- `SKILL.md` at the repo root — owned by [Methodology](AGENTS-METHODOLOGY.md); it is the generator skill, not a template
- `examples/**` — owned by [Examples](AGENTS-EXAMPLES.md); examples are completed instances, not skeletons

## Architecture and invariants

`templates/single-incident.md` covers investigations that finish in one
session. `templates/multi-phase-investigation/` is a router-plus-phases
structure for investigations spanning sessions; its `SKILL.md` routes and its
phase files execute.

Invariants that must stay true:

- Templates consume methodology vocabulary (tiers, labels, tags) exactly as
  defined — no template-local redefinitions.
- The multi-phase router detects progress from produced artifacts, never from
  chat history.
- Every phase file is independently invocable and declares its parent router.
- Placeholders use `{braces}` and every placeholder is resolvable from the
  investigation itself.

## Common mistakes

| Mistake | Correction |
| ------- | ---------- |
| Adding a new evidence label inside a template | Labels are methodology-owned; propose the change there first |
| Adding a phase without a progress artifact | Every phase must leave a file whose existence proves completion |
| Duplicating the full evidence hierarchy into a template | Reference it; templates stay lean |
| Editing a template without checking its worked example | Examples instantiate templates; verify they still align |

## Verification

- [ ] Every `{placeholder}` in changed templates is defined by the surrounding text
- [ ] `templates/multi-phase-investigation/SKILL.md` lists every phase file that exists on disk, and no others
- [ ] Vocabulary in changed sections appears in root `SKILL.md` (no invented labels or tiers)

## Adjacent contexts

- [Methodology](AGENTS-METHODOLOGY.md) — semantics changes originate there; templates follow
- [Examples](AGENTS-EXAMPLES.md) — after a template structure change, examples using it must be re-verified

---

Last reviewed: 2026-07-11
