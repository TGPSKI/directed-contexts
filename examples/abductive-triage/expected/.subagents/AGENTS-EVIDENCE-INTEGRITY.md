---
name: evidence-integrity
kind: policy
description: Evidence labels, the coordinate gate, and artifact integrity across all contexts.
---

# Evidence integrity

## Scope

The cross-cutting guarantee that makes the methodology trustworthy: evidence
labels mean the same thing everywhere, the coordinate gate is never bypassed,
and investigation artifacts remain auditable. Applies wherever those
mechanisms are defined, instantiated, or demonstrated.

This is a **policy overlay**: it governs a cross-cutting concern across paths
owned by primary contexts. It claims no exclusive paths and grants no
authority.

## Policy surface

- The four evidence labels (DEFINITIVE, CONFIG, SOCIAL, ANECDOTAL) and the STATED/INFERRED/MISSING intake tags, wherever they appear
- The Tier 1 coordinate-resolution gate and everything that conditions on it
- The structure and completeness of produced investigation artifacts

## Affected contexts

- [Methodology](AGENTS-METHODOLOGY.md) — defines the labels and the gate
- [Templates](AGENTS-TEMPLATES.md) — instantiates them in workflow skeletons
- [Examples](AGENTS-EXAMPLES.md) — demonstrates them in worked narratives

## Invariants

- A label's trust level is defined once, in the methodology; every other use
  is a reference, not a redefinition.
- No template or example may reach Tier 2 activity without a visible Tier 1
  resolution (COORDINATES VERIFIED or a coordinate-mismatch close-out).
- SOCIAL consensus never upgrades to verification; only a DEFINITIVE check does.
- Artifacts record enough provenance (source, timestamp, label) that a later
  reader can re-verify every claim.

## Activation

Add this overlay to a task when:

| Signal | Example |
| ------ | ------- |
| A change touches label definitions or their trust ordering | Renaming ANECDOTAL, adding a label |
| A change conditions, weakens, or reorders the coordinate gate | Making Tier 1 skippable for "obvious" bugs |
| A change alters what an investigation artifact must contain | Dropping the source column from a fact table |
| A new example or template demonstrates evidence handling | Any new `examples/*` directory |

## Review checklist

- [ ] Labels in the diff match root `SKILL.md` definitions exactly (names, casing, trust levels)
- [ ] No new path reaches Tier 2 without passing through Tier 1
- [ ] Fact tables in changed files retain source and tag columns
- [ ] Any SOCIAL-to-verified transition in the diff cites a DEFINITIVE check

---

Last reviewed: 2026-07-11
