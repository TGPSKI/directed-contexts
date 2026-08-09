---
name: phase-01-coordinate-check
description: "Verify the repository's coordinate system — root, package layout, source classification, instruction surfaces — before any boundary modeling."
parent: directed-contexts
metadata:
  author: TGPSKI
  version: "0.1"
---

# Phase 1: Coordinate Check

> Verify the coordinates before investigating the system.

Borrowed from [Abductive Triage](https://github.com/TGPSKI/abductive-triage):
the most common way a generated context set goes wrong is not bad boundary
judgment — it is modeling the wrong tree. This phase establishes where the
repository actually is and what actually counts as source. **No files are
generated in this phase.**

## Step 1: Deterministic inventory

**Inspect**: If not already run, execute the scanner:

```bash
go run scripts/contextctl.go scan --repo /path/to/target/repo
```

The scan establishes, without asking the user:

- repository and workspace root;
- monorepo/package roots (build manifests: `go.mod`, `package.json`,
  `pyproject.toml`, `Cargo.toml`, `pom.xml`, `Makefile`, …);
- languages and manifests;
- source versus generated/vendor/build trees;
- existing `AGENTS.md`, `CLAUDE.md`, `CODEX.md`, skills, and native agents,
  and which of them is the repository's primary instruction surface
  (`instruction_surfaces.primary_surface`);
- CODEOWNERS and ownership documentation;
- entry points, binaries, APIs, and deployment units;
- build, test, lint, and validation commands (from Makefile targets and
  package-manager scripts — read, never executed);
- symlinks and paths escaping the repository;
- likely policy surfaces: security, operations, performance, quality.

Never ask the user anything the scan already answered.

## Step 2: Classify the tree

**Inspect** the scan's path classification. Every top-level tree must land in
exactly one bucket before boundary modeling:

| Bucket    | Signals                                                            | Treatment in later phases       |
| --------- | ------------------------------------------------------------------ | ------------------------------- |
| Source    | Hand-edited, reviewed, imported by builds                          | Candidate for ownership         |
| Generated | Marked `DO NOT EDIT`, emitted by codegen, rebuilt from source      | Owned by the generating context |
| Vendored  | `vendor/`, `node_modules/`, lockfile-managed copies                | Never owned; excluded           |
| Archived  | `attic/`, `deprecated/`, frozen trees                              | Excluded; note in router if large |
| Fixtures  | `testdata/`, golden files, example inputs                          | Owned by the context whose tests use them |

**Decide**: If the scan's classification is ambiguous for any tree, ask the
user to classify it — this is one of the few questions Phase 1 may ask.

## Step 3: Compare declared vs. actual ownership

**Inspect**: Cross-check three sources against each other:

1. **Declared**: CODEOWNERS rules, ownership docs, existing `AGENTS.md` text.
2. **Structural**: package roots and dependency direction from the scan.
3. **Stated**: anything the user has already said about team boundaries.

| Finding                                            | Action                                            |
| -------------------------------------------------- | ------------------------------------------------- |
| All three agree                                     | Record as high-confidence evidence for Phase 2    |
| CODEOWNERS contradicts package structure            | Present both; ask which is authoritative          |
| Existing `AGENTS.md` claims paths that don't exist  | Record as drift; the codebase wins                |
| No declared ownership anywhere                      | Proceed on structural evidence alone              |

## Step 4: Gate

Do not continue to Phase 2 until every row below resolves to **Continue**:

| State                                     | Action                                           |
| ----------------------------------------- | ------------------------------------------------ |
| Root and package layout clear             | Continue                                         |
| Multiple plausible roots (nested repos, workspaces) | Ask user to select the root             |
| Generated/vendor paths mixed with source  | Classify (Step 2) before continuing              |
| Existing instructions conflict            | Present conflict and request authority decision  |
| Existing router already valid (`contextctl check` passes) | Route to audit mode (`references/lifecycle.md`) |
| Symlinks escape the repository            | Note them; scanner already refused to follow — confirm they aren't load-bearing source |

## Output

A short coordinate summary the user confirms, carried forward to Phase 2:

```markdown
- Root: {path}
- Package roots: {list}
- Source trees: {list} | Generated: {list} | Vendored: {list}
- Instruction surfaces: {list, with router/context/skill/persona classification}
- Primary instruction surface: {path, or "none"}
- Declared ownership: {CODEOWNERS summary or "none"}
- Build/test commands: {list}
- Unresolved questions: {none, or the questions asked above}
```

**Next phase**: `references/phase-02-boundary-model.md`
