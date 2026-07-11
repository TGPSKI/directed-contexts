---
name: spec
kind: domain
description: The versioned specification documents under spec/.
---

# Specification

## Scope

The normative text of the security-context specification: versioned documents
under `spec/versions/` and the `security-context-latest.md` symlink that names
the current one. What a field *means* is decided here and only here.

## Load or spawn

| Task shape                                     | Mode                                   |
| ---------------------------------------------- | -------------------------------------- |
| Clarifying wording in the current draft        | Load this file inline                  |
| Drafting a new spec version                    | Spawn one subagent scoped by this file |
| A semantics change rippling into schema/tools  | This context is primary; spawn one subagent per affected implementation |

## Owned paths

- `spec/**` — versioned specification documents and the latest-version symlink

## Exclusions

- `schema/**`, `examples/**` — owned by [Schema and examples](AGENTS-SCHEMA.md); the schema encodes the spec, it is not the spec
- `decisions/**` — owned by [Governance and release](AGENTS-GOVERNANCE.md); proposals decide *whether*, the spec records *what*

## Architecture and invariants

`spec/versions/security-context-vX.Y.md` files are immutable once released;
`spec/security-context-latest.md` is a symlink to the current version.
Release mechanics (copying, re-linking) live in the Makefile, owned by
governance.

Invariants that must stay true:

- Released version files are never edited; changes produce a new version.
- Every normative field in the spec has a corresponding schema constraint and
  validator behavior — no spec-only fields.
- The latest symlink always resolves to a file in `spec/versions/`.
- Terminology stays consistent with the trust model (see the security
  semantics overlay): declarations are context, not authority.

## Common mistakes

| Mistake | Correction |
| ------- | ---------- |
| Editing a released version file in place | Draft the change for the next version via a proposal |
| Adding a field to the spec without schema/validator follow-up | File the cross-domain work; spec is primary, implementations must land with it |
| Describing a declaration as if scanners must obey it | Declarations inform scanners; scanners decide weight |

## Verification

- [ ] `make lint` passes (includes the latest-symlink integrity check)
- [ ] Every field added or changed in the diff appears in `schema/security-context-v1.schema.json` or in a linked follow-up change
- [ ] Released files under `spec/versions/` are untouched by the diff

## Adjacent contexts

- [Schema and examples](AGENTS-SCHEMA.md) — schema encodes what this context decides
- [Validator tooling](AGENTS-VALIDATOR.md) — enforcement follows the spec text
- [Generator workflow](AGENTS-GENERATOR.md) — the interview and scan must collect exactly what the spec defines
- [Governance and release](AGENTS-GOVERNANCE.md) — versioning and proposal mechanics

---

Last reviewed: 2026-07-11
