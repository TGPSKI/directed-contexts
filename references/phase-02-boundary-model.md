---
name: phase-02-boundary-model
description: "Construct candidate ownership domains from weighted evidence, resolve ambiguous boundaries with competing hypotheses, and produce a confirmed boundary table."
parent: directed-contexts
metadata:
  author: TGPSKI
  version: "0.1"
---

# Phase 2: Boundary Model

Turn the Phase 1 coordinate summary into a confirmed set of ownership
boundaries. **This phase writes nothing** — its output is a proposal table the
user confirms.

**Carry forward from prior phases**: repo root, package roots, source
classification, instruction-surface inventory, declared-ownership findings.

## Step 1: Gather boundary evidence

Construct candidate domains using weighted evidence, strongest first:

1. **Package/build boundary** — separate manifests, independent builds
2. **Entry-point/runtime boundary** — distinct binaries, services, deployables
3. **Dependency direction** — who imports whom; splits should not cut cycles
4. **CODEOWNERS boundary** — declared review ownership
5. **Domain vocabulary** — distinct nouns in identifiers, docs, and comments
6. **Test locality** — tests that exercise one subtree only
7. **Git co-change clusters** — files that commit together, when history is available
8. **Distinct validation commands** — different `make` targets or CI jobs
9. **Distinct authoring audience** — spec authors vs. tool maintainers vs. ops
10. **Trust or operational boundary** — privilege, exposure, or deploy-unit seams

Evidence 1–3 comes from the scan output. 4–10 may need targeted inspection —
read samples, don't exhaustively crawl.

## Step 2: Resolve ambiguous boundaries

Where two partitionings are plausible, run competing hypotheses (the
Abductive Triage mechanism) instead of picking silently:

| Boundary hypothesis              | Evidence                | Contradiction                 | Cheapest check                |
| -------------------------------- | ----------------------- | ----------------------------- | ----------------------------- |
| Split by top-level directory     | Independent build files | Shared internal packages      | Inspect dependency edges      |
| Split by runtime subsystem       | Separate entry points   | Files co-change frequently    | Inspect git co-change history |
| Split tests into quality context | Shared test policy      | Tests encode domain semantics | Sample representative tests   |

Run the cheapest check first. If the check resolves it, record the evidence.
If it doesn't, the boundary is genuinely ambiguous — that's a user question.

## Step 3: Identify policy overlays

Cross-cutting concerns become overlays, not primary contexts:

| Signal                                             | Candidate overlay |
| -------------------------------------------------- | ----------------- |
| Auth/trust/secret handling spanning packages       | Security          |
| Hot paths, budgets, benchmarks spanning packages   | Performance       |
| Deploy/release/observability surfaces              | Operations        |
| Test policy, lint rules, review standards          | Quality           |

An overlay earns its file only when its rules are (a) cross-cutting, (b) not
derivable from a primary context, and (c) actionable at review time.

## Step 4: Propose the boundary table

Produce this table **before writing anything**:

| Proposed context | Kind    | Primary paths                       | Why these belong together            | Adjacent contexts     | Confidence |
| ---------------- | ------- | ----------------------------------- | ------------------------------------ | --------------------- | ---------- |
| Runtime          | domain  | `internal/runner`, `internal/tool`  | Same execution path and test surface | Core, security        | High       |
| Worker           | domain  | `internal/queue`, `internal/worker` | Background execution lifecycle       | Runtime, operations   | High       |
| Security overlay | policy  | No exclusive paths                  | Cross-cutting trust policy           | All affected contexts | High       |

Rules the table must satisfy:

- Primary ownership sets are **disjoint**.
- Policy overlays reference packages but do not claim them.
- Do not create one context per directory.
- Split on behavioral and review boundaries, not merely tree shape.
- Prefer fewer coherent contexts. The healthy count scales with the number
  of independent review surfaces, not with an absolute cap: a small repo
  partitions into 2–7 primaries; a large multi-subsystem runtime (the
  [leather](https://github.com/TGPSKI/leather) prototype runs ~12 primaries
  plus overlays) earns more only while each boundary still carries its own
  mistakes and verification. The test is never the count: if two contexts
  would share a common-mistakes table or a verification checklist, they are
  one context.
- Every context has a **one-sentence boundary definition** (becomes its
  frontmatter `description`).
- Every source path from Phase 1 is either owned or deliberately left
  unowned with a stated reason.

Present the file set the table implies alongside it, so the user sees every
path Phase 3 will write before confirming:

| File                                          | What it is                              |
| --------------------------------------------- | --------------------------------------- |
| `AGENTS.md`                                   | Router; replaces or absorbs any existing root file |
| `.subagents/README.md`                        | Context index                           |
| `.subagents/AGENTS-{DOMAIN}.md`               | One per row of the table above          |
| `.subagents/route-cases.json`                 | Route fixtures                          |
| `.agents/skills/maintain-directed-contexts/SKILL.md` | Lifecycle skill, if accepted     |
| `.github/ISSUE_TEMPLATE/agent-work-item.md`   | Issue template, unless the repo is not on GitHub |

## Step 5: Confirm

**Decide**: Present the table. Ask the user **only** about medium- or
low-confidence rows:

| Confidence | Action                                                      |
| ---------- | ----------------------------------------------------------- |
| High       | State the boundary and its evidence; do not ask             |
| Medium     | Present the competing hypothesis table; ask user to pick    |
| Low        | Ask; offer "leave unowned for now" as an explicit option    |

If the user rejects a boundary, re-derive from Step 1 evidence — do not
haggle row by row.

## Output

The confirmed boundary table, plus for each context: name (kebab-case), kind,
one-sentence boundary definition, owned path globs, adjacencies. Carried
forward to Phase 3.

**Next phase**: `references/phase-03-generate.md`
