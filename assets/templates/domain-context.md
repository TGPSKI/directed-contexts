---
name: {domain-name}
kind: domain
description: {ONE_SENTENCE_BOUNDARY_DEFINITION}
---

# {CONTEXT_TITLE}

## Scope

{ONE_SENTENCE_BOUNDARY_DEFINITION_EXPANDED_TO_A_SHORT_PARAGRAPH}

## Load or spawn

| Task shape                                  | Mode                       |
| ------------------------------------------- | -------------------------- |
| Narrow change within these paths            | Load this file inline      |
| Noisy investigation or large refactor here  | Spawn one subagent scoped by this file |
| This domain plus others, independent edits  | Spawn per domain; orchestrator merges |

A subagent scoped by this context inherits the caller's permissions; this
file grants no additional authority.

## Owned paths

<!-- The exclusive primary claim. Globs are repo-root-relative; `dir/**` for
     subtrees, bare filename for exact files. Must be disjoint from every
     other domain context. -->

- `{GLOB_1}` — {what lives here}
- `{GLOB_2}` — {what lives here}

## Exclusions

<!-- Paths a reader would assume belong here but don't. Point to the owner. -->

- `{NEARBY_PATH}` — owned by [{OTHER_CONTEXT}](AGENTS-{OTHER}.md); {why}

## Architecture and invariants

{HOW_THE_DOMAIN_WORKS: key components, data flow, dependency direction}

Invariants that must stay true:

- {INVARIANT_1}
- {INVARIANT_2}

### Contracts

<!-- Optional: author-facing or runtime contracts (APIs, file formats,
     schemas) this domain exposes. Delete the subsection if none. -->

{CONTRACTS}

## Common mistakes

| Mistake | Correction |
| ------- | ---------- |
| {KNOWN_FAILURE_MODE} | {WHAT_TO_DO_INSTEAD} |

## Verification

<!-- Only commands confirmed to exist in this repo. -->

- [ ] `{BUILD_OR_TEST_COMMAND}` passes
- [ ] {CONCRETE_MANUAL_CHECK involving a real path}

## Adjacent contexts

- [{NEIGHBOR_TITLE}](AGENTS-{NEIGHBOR}.md) — {handoff rule: when work crosses into it}

---

Last reviewed: {YYYY-MM-DD}
