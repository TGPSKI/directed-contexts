# Golden example: security-context-spec

A context set generated for
[TGPSKI/security-context-spec](https://github.com/TGPSKI/security-context-spec),
pinned in [source.json](source.json). This example proves mixed
spec/tooling/workflow ownership: normative text, a machine-readable schema, a
Go CLI, an agent skill with a scanner, and a governance process all coexist
in one repository with clean boundaries.

## Why these boundaries

| Context | Boundary rationale |
| ------- | ------------------ |
| Specification | `spec/**` is immutable-once-released normative text with its own audience (spec authors) and its own lifecycle (versioned releases). Evidence: distinct validation (symlink integrity), distinct authoring audience, trust boundary (authority source). |
| Schema and examples | `schema/**` and `examples/**` co-change (every schema change needs a demonstrating example) and share one gate (`make validate`). Evidence: distinct validation command and test locality. |
| Generator workflow | `skills/**` is a self-contained skill with its own Go module, tests, and threat model (read-only scanning). Evidence: package/build boundary and trust boundary. |
| Validator tooling | `tools/**` is an independent Go module with a different role (judgment) than the generator (production). Evidence: package/build boundary and dependency direction — both consume the schema, neither imports the other. |
| Governance and release | `decisions/**`, `.github/**`, `Makefile`, and community docs change for process reasons on a release cadence. Evidence: CODEOWNERS-style review surface and distinct audience (maintainers). |
| Security semantics (overlay) | "What may a declaration suppress?" cuts across all four technical domains and can't be answered inside any one of them. An overlay keeps the trust model single-sourced without claiming paths. |

Note the deliberately coarse globs (`skills/**`, `tools/**` rather than their
deeper subpaths): each tree has exactly one occupant today, and coarse claims
keep new files inside automatically owned.

## Layout

- `source.json` — pinned source commit metadata
- `inventory.json` — deterministic `contextctl scan` snapshot at that commit
- `expected/` — the complete generated context set, issue template included

## Validate

From the repository root:

```bash
make check-examples
```
