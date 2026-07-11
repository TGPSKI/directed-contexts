---
name: schema
kind: domain
description: The JSON Schema and the example files that instantiate it.
---

# Schema and examples

## Scope

The machine-readable encoding of the specification
(`schema/security-context-v1.schema.json`) and the example
`.security-context.yaml` files that demonstrate valid usage across platform
archetypes (kubernetes service, serverless, data pipeline, …).

## Load or spawn

| Task shape                             | Mode                                   |
| -------------------------------------- | -------------------------------------- |
| Adding or fixing an example file       | Load this file inline                  |
| Schema restructuring                   | Spawn one subagent scoped by this file |
| Implementing a spec change             | [Specification](AGENTS-SPEC.md) is primary; this context implements |

## Owned paths

- `schema/**` — the JSON Schema
- `examples/**` — one valid example per platform archetype, plus `minimal.yaml`

## Exclusions

- `spec/**` — owned by [Specification](AGENTS-SPEC.md); the schema encodes decisions made there
- `tools/**` — owned by [Validator tooling](AGENTS-VALIDATOR.md), even though it consumes the schema

## Architecture and invariants

The schema is the single machine-readable contract; the validator loads it,
and every example file must validate against it. Examples double as
regression fixtures: `make validate` runs the validator over all of them.

Invariants that must stay true:

- The schema never permits what the spec forbids, and never requires what the
  spec leaves optional.
- Every example validates; `minimal.yaml` stays the smallest valid file.
- Each example demonstrates a distinct archetype — no near-duplicates.
- Enum additions are backward compatible within a major schema version.

## Common mistakes

| Mistake | Correction |
| ------- | ---------- |
| Tightening a constraint the spec text doesn't require | Change the spec first via proposal, then the schema |
| Adding an example without running validation | `make validate` is the gate; examples are fixtures |
| Fixing a validator bug by loosening the schema | Fix the validator under `tools/`; keep the schema true to the spec |

## Verification

- [ ] `make validate` passes over all examples
- [ ] `make lint` passes (includes JSON Schema syntax check)
- [ ] New enum values or fields appear in at least one example

## Adjacent contexts

- [Specification](AGENTS-SPEC.md) — semantics upstream of every schema change
- [Validator tooling](AGENTS-VALIDATOR.md) — enforcement logic that consumes this schema
- [Generator workflow](AGENTS-GENERATOR.md) — generated files must validate against this schema

---

Last reviewed: 2026-07-11
