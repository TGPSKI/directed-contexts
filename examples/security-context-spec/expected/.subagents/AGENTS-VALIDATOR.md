---
name: validator
kind: domain
description: The Go validator CLI under tools/.
---

# Validator tooling

## Scope

The `security-context-validate` CLI: schema conformance plus the semantic
checks the schema alone can't express (expiry rules, cross-field
consistency). It is the executable judgment of the specification and the CI
gate for every example file.

## Load or spawn

| Task shape                              | Mode                                   |
| ---------------------------------------- | -------------------------------------- |
| Fixing a validation bug                  | Load this file inline                  |
| Adding a semantic check                  | Load this file inline                  |
| Implementing a spec semantics change     | [Specification](AGENTS-SPEC.md) is primary; this context implements enforcement |

## Owned paths

- `tools/**` — validator sources and tests

## Exclusions

- `schema/**` — owned by [Schema and examples](AGENTS-SCHEMA.md); the validator consumes it
- `skills/**` — owned by [Generator workflow](AGENTS-GENERATOR.md); generation and validation stay separate binaries

## Architecture and invariants

A stdlib-plus-schema Go CLI: parse the YAML, check it against the JSON
Schema, then run semantic rules the schema can't encode. Exit code is the
contract — CI and the Makefile's `validate` loop depend on it.

Invariants that must stay true:

- Every rule the validator enforces traces to normative spec text; no
  validator-invented policy.
- Semantic checks that can't be expressed in the schema (dates, cross-field
  rules) live here, not as schema hacks.
- Non-zero exit on any failure; machine-quiet success.
- The validator never mutates its input.

## Common mistakes

| Mistake | Correction |
| ------- | ---------- |
| Enforcing a rule that isn't in the spec | Propose it; spec text first, enforcement second |
| Silently passing unknown fields | Unknown fields are findings; the spec is closed |
| Duplicating a check the schema already performs | Let the schema layer do structural work; add only semantics |

## Verification

- [ ] `make test` passes (validator unit tests)
- [ ] `make validate` passes over all example files
- [ ] A deliberately broken example (bad enum, expired risk) fails with non-zero exit

## Adjacent contexts

- [Specification](AGENTS-SPEC.md) — the authority for every enforced rule
- [Schema and examples](AGENTS-SCHEMA.md) — structural layer and regression fixtures
- [Generator workflow](AGENTS-GENERATOR.md) — produces the files this tool judges

---

Last reviewed: 2026-07-11
