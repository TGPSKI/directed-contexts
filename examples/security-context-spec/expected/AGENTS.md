# security-context-spec — Agent Instructions

A versioned specification for `.security-context.yaml` files, with a JSON
Schema, a Go validator, a deterministic scanner + generator skill, and a
proposal-driven governance process. This file routes work to bounded
ownership contexts under `.subagents/`.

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

- Released spec versions are immutable; changes land as new versions through the proposal process.
- The spec document is authoritative; schema, validator, and generator implement it, never extend it.
- Run the full local gate before opening a PR (lint, format check, tests, example validation).

## Context routing

| You're working on… | Load this context | Owns |
| ------------------ | ----------------- | ---- |
| Specification text and versioned documents | [Specification](.subagents/AGENTS-SPEC.md) | `spec/**` |
| JSON Schema and example files | [Schema and examples](.subagents/AGENTS-SCHEMA.md) | `schema/**`, `examples/**` |
| The generator skill and its scanner | [Generator workflow](.subagents/AGENTS-GENERATOR.md) | `skills/**` |
| The validator CLI | [Validator tooling](.subagents/AGENTS-VALIDATOR.md) | `tools/**` |
| Proposals, versioning, release and CI surfaces | [Governance and release](.subagents/AGENTS-GOVERNANCE.md) | `decisions/**`, `.github/**`, `Makefile` |

## Policy overlays

| Concern | Add this context | Applies when |
| ------- | ---------------- | ------------ |
| Security semantics and trust model | [Security semantics](.subagents/AGENTS-SECURITY-SEMANTICS.md) | A change alters what a security declaration means, detects, or suppresses |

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
