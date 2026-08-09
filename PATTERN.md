# The Directed Contexts Pattern

> Generate bounded codebase ownership contexts that agents can load inline or spawn in isolation.

A **Directed Context** is a repository-owned instruction module with an explicit
domain, owned paths, invariants, adjacent contexts, and verification contract.
It can be loaded into the current agent context for focused work or used to
scope an isolated subagent for complex work.

The pattern sits beside [Directed Workflows](https://github.com/TGPSKI/directed-workflows):
where a directed workflow encodes a *process* an agent walks a user through, a
directed context encodes a *territory* an agent operates inside.

---

## Core model

> The codebase is the state. `AGENTS.md` is the map. `.subagents/*.md` are
> bounded ownership contexts. The runtime chooses whether to load or spawn.

A repository adopting the pattern contains:

```text
target-repo/
├── AGENTS.md                          # Context Router
├── .subagents/
│   ├── README.md                      # Context index
│   ├── AGENTS-{DOMAIN-A}.md           # Directed context (primary)
│   ├── AGENTS-{DOMAIN-B}.md           # Directed context (primary)
│   └── AGENTS-{POLICY}.md             # Directed context (policy overlay)
└── .agents/
    └── skills/
        └── maintain-directed-contexts/
            └── SKILL.md               # Optional lifecycle skill
```

Everything is portable Markdown. No file requires Claude, Codex, Copilot,
Leather, or any particular subagent implementation.

## Vocabulary

| Term                 | Meaning                                                              |
| -------------------- | -------------------------------------------------------------------- |
| **Context Router**   | Root `AGENTS.md`; maps work signals and paths to contexts            |
| **Directed Context** | One `.subagents/AGENTS-{DOMAIN}.md` module                           |
| **Context Set**      | The router plus every directed context                               |
| **Primary context**  | The sole owner of a package/path                                     |
| **Policy overlay**   | Cross-cutting security, performance, operations, or quality context  |
| **Inline load**      | Read the context into the current session                            |
| **Isolated spawn**   | Start a subagent scoped by that context                              |
| **Route case**       | A representative task with an expected context selection             |
| **Context drift**    | Codebase structure or behavior no longer matching the router/guides  |

## Invariants

These hold for every valid context set. `contextctl check` enforces the
mechanical ones.

1. **Contexts are instructions, not authorization.** `.subagents/*.md` are
   context modules, not necessarily native custom-agent definitions. Ownership
   is a coordination boundary, not filesystem or tool authorization. A spawned
   subagent inherits the caller's permissions; it receives no additional
   authority.
2. **Load or spawn is the runtime's choice.** A harness with native subagents
   may spawn one scoped by a context. A harness without subagents loads the
   same context inline. Every context must work both ways.
3. **Universal rules are inherited, never relaxed.** Rules in the root
   `AGENTS.md` always apply. A domain context may add constraints; it may not
   loosen root rules, and root rules are not duplicated into every guide.
4. **One primary owner per path.** Every owned path has exactly one primary
   context. Primary ownership sets are disjoint.
5. **Overlays reference, never claim.** A policy overlay applies to paths owned
   by primary contexts. It declares a policy surface and activation
   conditions, never exclusive paths.
6. **The Markdown is canonical.** The routing table in `AGENTS.md` is the
   source of truth. There is no hidden manifest; tooling parses and validates
   the Markdown contract directly.
7. **Contexts earn their existence.** A repository too small to partition gets
   one concise `AGENTS.md` and no `.subagents/` directory. Boundaries follow
   behavior and review surfaces, not directory shape.

## Context kinds

Every directed context declares frontmatter:

```yaml
---
name: runtime               # kebab-case identifier, unique in the set
kind: domain                # domain | policy
description: One-sentence boundary definition.
---
```

### Domain context (primary owner)

Required sections, in order:

| Section                        | Content                                                      |
| ------------------------------ | ------------------------------------------------------------ |
| `## Scope`                     | One-sentence boundary definition, expanded                   |
| `## Load or spawn`             | When to read inline vs. spawn isolated                       |
| `## Owned paths`               | Bulleted `` `path` `` globs; the exclusive primary claim     |
| `## Exclusions`                | Paths a reader might assume are owned here but are not       |
| `## Architecture and invariants` | How the domain works; what must stay true                  |
| `## Common mistakes`           | Status-action table of known failure modes                   |
| `## Verification`              | Concrete commands/paths proving a change is sound            |
| `## Adjacent contexts`         | Links to neighboring contexts and the handoff rule           |

Footer: `Last reviewed: YYYY-MM-DD`

### Policy context (overlay)

Required sections, in order:

| Section                 | Content                                                    |
| ----------------------- | ---------------------------------------------------------- |
| `## Scope`              | The cross-cutting concern in one sentence, expanded        |
| `## Policy surface`     | What the overlay governs (semantics, not exclusive paths)  |
| `## Affected contexts`  | Links to the primary contexts it applies to                |
| `## Invariants`         | Trust/performance/operations rules that must hold          |
| `## Activation`         | Conditions under which the overlay must be added to a task |
| `## Review checklist`   | Concrete checks a reviewer runs                            |

Footer: `Last reviewed: YYYY-MM-DD`

## The Context Router

The root `AGENTS.md` keeps universal rules and a thin routing surface. It never
authors domain content.

Routing procedure (verbatim contract):

```markdown
1. Read this file.
2. Identify the task domain.
3. Load the matching context inline for focused work.
4. Spawn a context-scoped subagent for complex or independent work.
5. For cross-domain work, select one primary owner and applicable overlays.
6. Merge and verify all returned work in the orchestrating session.
```

Primary routing table (one row per domain context):

| You're working on… | Load this context | Owns |
| ------------------ | ----------------- | ---- |

Policy-overlay table (one row per policy context):

| Concern | Add this context | Applies when |
| ------- | ---------------- | ------------ |

Execution table:

| Task shape                             | Action                                 |
| -------------------------------------- | -------------------------------------- |
| One domain, narrow change              | Load inline                            |
| One domain, noisy investigation        | Spawn one scoped subagent              |
| Multiple independent domains           | Spawn one per domain                   |
| Multiple domains editing the same file | Keep one writer; use others for review |
| Harness has no subagent support        | Load contexts sequentially             |
| Route remains ambiguous                | Inspect minimally, then ask            |

## Ownership matching

Owned paths are repo-root-relative globs, one per bullet in `## Owned paths`:

- `` `SKILL.md` `` — an exact file
- `` `templates/**` `` — a directory subtree (trailing `/` is equivalent)
- `` `internal/runner/**` `` — a nested subtree

A task path matches the context whose pattern covers it. Because primary
ownership sets are disjoint, at most one primary context matches any path.
Paths matching no context are **unowned** — a drift signal, not an error at
routing time (route to the nearest adjacent context and flag it).

## Route cases

A context set ships representative task fixtures so routing is testable:

```json
{
  "task": "Change accepted-risk expiry validation",
  "paths": ["spec/", "schema/", "tools/validate/"],
  "expected_primary": ["spec", "validator"],
  "expected_overlays": ["security-semantics"],
  "recommended_mode": "spawn-multiple"
}
```

- `paths` may be empty for semantic tasks; such cases document expected
  routing but are validated only for context existence.
- `expected_primary` / `expected_overlays` use frontmatter `name` values.
- `recommended_mode` ∈ `inline | spawn-single | spawn-multiple | ask`.

A good suite covers: narrow single-context cases, semantic tasks without
paths, cross-domain tasks, policy-overlay tasks, ambiguous tasks, same-file
collision cases, and inline-versus-spawn decisions.

## Classifying instruction files

The pattern coexists with other instruction surfaces. Classification rules:

| File                                   | Classification                                        |
| -------------------------------------- | ----------------------------------------------------- |
| Root `AGENTS.md` with routing table    | Context Router                                        |
| `.subagents/AGENTS-*.md`               | Directed context (kind per frontmatter)               |
| `.agents/skills/*/SKILL.md`            | Skill — a *process*, not a territory                  |
| `.claude/agents/*.md`, `.github/agents/*`, `.opencode/agents/*.md` | Native persona — runtime-specific agent definition |
| Nested `AGENTS.md` in a subdirectory   | Hierarchical scope — candidate for adoption as a context |
| `CLAUDE.md`, `CODEX.md`                | Harness-specific alias — should defer to `AGENTS.md`  |

A **persona** configures *who the agent is* for a runtime. A **directed
context** describes *what part of the repo it is working in*. A **skill**
describes *how to perform a process*. A native persona may load a directed
context; a directed context never depends on a persona existing.

Three reference personas that consume a context set — route, execute, audit —
are in [personas/](personas/). They are illustrations, not contract: nothing in
this specification requires them, and `contextctl` does not read them.

## Relationship to nested `AGENTS.md`

Hierarchical nested `AGENTS.md` files scope instructions by directory
position. Directed contexts scope by declared ownership, which also covers
semantic boundaries that don't align with the tree (overlays, split
directories, co-owned tooling). During adoption, nested files are either
retained (when a harness auto-loads them and their content is purely local) or
consolidated into contexts referenced from the router. Do not run both systems
for the same paths — one map per territory.

## Lifecycle

| Event                                   | Response                                        |
| --------------------------------------- | ----------------------------------------------- |
| New package/subtree appears             | `contextctl drift` flags it unowned; assign it  |
| Owned path deleted or renamed           | Drift flags it; update the owning context       |
| Context exceeds split threshold         | Split along a behavioral boundary               |
| Two contexts always co-change           | Merge them                                      |
| Review date exceeds max age             | Re-read the guide against the code; re-date it  |
| Router and guides disagree              | The codebase wins; fix the Markdown             |

The optional `maintain-directed-contexts` skill packages this loop for the
target repository.
