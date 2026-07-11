---
name: methodology
kind: domain
description: The abductive reasoning methodology - tiers, evidence hierarchy, and the skill entry point.
---

# Methodology

## Scope

The intellectual core of the repository: the two-tier reasoning loop, the
evidence hierarchy, the coordinate-resolution gate, and the skill entry point
agents load to run investigations. Anything that changes *how an agent
reasons* belongs here.

## Load or spawn

| Task shape                                        | Mode                                   |
| ------------------------------------------------- | -------------------------------------- |
| Wording, table, or single-section change          | Load this file inline                  |
| Restructuring tiers, phases, or evidence semantics | Spawn one subagent scoped by this file |
| Semantics change that propagates to templates/examples | This context is primary; spawn reviewers per affected domain |

A subagent scoped by this context inherits the caller's permissions; this
file grants no additional authority.

## Owned paths

- `SKILL.md` — skill entry point: reasoning loop, evidence hierarchy, Tier 1/Tier 2 procedure
- `THE_METHODOLOGY.md` — long-form methodology derivation and rationale
- `LANDSCAPE.md` — survey of adjacent diagnostic approaches

## Exclusions

- `templates/**` — owned by [Templates](AGENTS-TEMPLATES.md); templates *apply* the methodology, they do not define it
- `examples/**` — owned by [Examples](AGENTS-EXAMPLES.md); examples *demonstrate* the methodology
- `README.md` — owned by [Repository quality](AGENTS-QUALITY.md)

## Architecture and invariants

`SKILL.md` is the operational surface; `THE_METHODOLOGY.md` is its
justification. The two must never disagree: every mechanism in `SKILL.md`
(tiers, labels, gates, scoring) has a corresponding derivation in
`THE_METHODOLOGY.md`.

Invariants that must stay true:

- Tier 1 (coordinate resolution) always gates Tier 2 (deep investigation);
  no path around the gate may be introduced.
- The evidence hierarchy stays four-valued: DEFINITIVE, CONFIG, SOCIAL,
  ANECDOTAL — and SOCIAL is never treated as verification.
- Intake facts are always tagged STATED, INFERRED, or MISSING, and MISSING
  facts scoring 4–5 block progression.
- Conditional logic is expressed as status-action tables, not prose.

## Common mistakes

| Mistake | Correction |
| ------- | ---------- |
| Editing `SKILL.md` mechanics without updating `THE_METHODOLOGY.md` | Change both in the same PR; the derivation must match the mechanism |
| Weakening the coordinate gate to "recommended" | The gate is mandatory; it is the pattern's core claim |
| Adding a fifth evidence label for convenience | Extend the meaning of an existing label or make the case in `THE_METHODOLOGY.md` first |
| Encoding template-specific detail here | Put it in the owning template under `templates/**` |

## Verification

- [ ] Every mechanism named in `SKILL.md` still has a matching section in `THE_METHODOLOGY.md`
- [ ] All conditional logic in changed sections is table-form (search changed text for "if you" prose)
- [ ] `templates/single-incident.md` and `templates/multi-phase-investigation/SKILL.md` still reference only labels and tiers that exist after the change

## Adjacent contexts

- [Templates](AGENTS-TEMPLATES.md) — when a semantics change requires template updates, this context leads and Templates follows
- [Examples](AGENTS-EXAMPLES.md) — examples must be re-verified after any label or tier change
- [Repository quality](AGENTS-QUALITY.md) — hand off README wording that merely summarizes the methodology

---

Last reviewed: 2026-07-11
