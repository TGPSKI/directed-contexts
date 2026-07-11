---
name: phase-03-generate
description: "Generate the directed context files, index, root router, optional lifecycle skill, and route-case fixtures from the confirmed boundary table."
parent: generate-directed-contexts
metadata:
  author: TGPSKI
  version: "0.1"
---

# Phase 3: Generate

Turn the confirmed boundary table into files. Show the user the **proposed
file set first**; write only after confirmation. If an `AGENTS.md` already
exists, get explicit confirmation before replacing it and preserve unrelated
existing instructions (see `references/adoption-existing-agents.md`).

**Carry forward from prior phases**: confirmed boundary table, context names,
kinds, boundary definitions, owned path globs, adjacencies, build/test
commands, source classification.

## Generation order

Generate in this order — contexts first prevents the router from pointing at
speculative files:

1. Directed context files (`.subagents/AGENTS-{DOMAIN}.md`)
2. `.subagents/README.md` index
3. Root `AGENTS.md` routing table
4. Optional lifecycle skill (`.agents/skills/maintain-directed-contexts/`)
5. Route-case fixtures (`.subagents/route-cases.json`)

## Step 1: Domain contexts

Use `assets/templates/domain-context.md` as the skeleton. Every primary
context contains, in order:

1. Frontmatter: `name`, `kind: domain`, `description` (the one-sentence
   boundary definition)
2. `## Scope` — the boundary definition, expanded
3. `## Load or spawn` — the load-or-spawn contract for this domain
4. `## Owned paths` — bulleted `` `glob` `` list; the exclusive claim
5. `## Exclusions` — paths a reader would assume are here but aren't, with
   pointers to the actual owner
6. `## Architecture and invariants` — how it works; dependency direction;
   what must stay true
7. Author-facing or runtime contracts, if the domain has them (subsection of
   architecture)
8. `## Common mistakes` — status-action table of known failure modes
9. `## Verification` — concrete commands and paths from the Phase 1 command
   inventory; never invent commands
10. `## Adjacent contexts` — links to neighbors and the handoff rule
11. Footer: `Last reviewed: YYYY-MM-DD` (today)

Content rules:

- Derive architecture claims from the code you inspected, not from the
  README's aspirations. When they disagree, the code wins.
- Verification checklists contain only commands confirmed to exist in the
  repo (Makefile targets, package scripts, CI steps).
- Do not restate root universal rules.
- Keep each guide under the size limit (default 400 lines); a guide that
  wants to be bigger is a split candidate.

## Step 2: Policy contexts

Use `assets/templates/policy-context.md`. Policy contexts replace owned paths
with:

- `## Policy surface` — what the overlay governs
- `## Affected contexts` — links to the primary contexts it applies to
- `## Invariants` — trust/performance/operations rules
- `## Activation` — when a task must add this overlay
- `## Review checklist` — concrete reviewer checks

This preserves the distinction between package ownership and cross-cutting
semantic ownership. An overlay never claims exclusive paths.

## Step 3: Index

Use `assets/templates/subagents-README.md`. One row per context: name, kind,
one-sentence description, link. The index and the router must agree exactly.

## Step 4: Root router

Use `assets/templates/AGENTS.md`. The router keeps universal rules and a thin
routing surface — it never authors domain content itself. It must contain:

1. The six-step routing procedure (verbatim from `PATTERN.md`)
2. Universal rules (build hygiene, commit conventions — whatever genuinely
   applies everywhere)
3. Primary routing table: `| You're working on… | Load this context | Owns |`
4. Policy-overlay table: `| Concern | Add this context | Applies when |`
5. Execution table (task shape → inline/spawn action, verbatim from
   `PATTERN.md`)

State clearly in the router:

- `.subagents/*.md` are context modules, not necessarily native custom-agent
  definitions.
- Ownership is a coordination boundary, not filesystem or tool authorization.
- A harness may spawn a native subagent when available; one without subagents
  loads the same context inline.
- Root universal rules always apply and cannot be relaxed by domain contexts.
- One path has exactly one primary owner but may have multiple policy
  overlays.

## Step 5: Lifecycle skill (optional)

**Decide**: Offer the lifecycle skill; default is yes for repos with CI.
Copy `assets/templates/maintain-directed-contexts/SKILL.md` into
`.agents/skills/maintain-directed-contexts/` in the target repo and fill the
placeholders (repo name, context list, drift thresholds).

## Step 6: Route-case fixtures

Write `.subagents/route-cases.json`: an array of route cases (format in
`PATTERN.md`). Cover at minimum:

- one narrow single-context case per primary context;
- one semantic task without paths;
- one cross-domain task;
- one policy-overlay task;
- one ambiguous task (`recommended_mode: "ask"`);
- one same-file collision case (one writer, others review);
- one inline-versus-spawn contrast pair.

## PR Checkpoint

**Title**: `Add directed contexts: router + {N} domain contexts + {M} overlays`

**Files to include**:
- `AGENTS.md`
- `.subagents/README.md`
- `.subagents/AGENTS-{...}.md` (every generated context)
- `.subagents/route-cases.json`
- `.agents/skills/maintain-directed-contexts/SKILL.md` (if accepted)

No unresolved `{placeholder}` tokens may remain in any generated file.

**Next phase**: `references/phase-04-validate.md`
