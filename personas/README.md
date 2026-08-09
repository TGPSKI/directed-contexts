# Reference personas

Three runtime personas that consume a directed-context set: one routes, one
executes inside a single context, one audits the set without writing. They are
working [opencode](https://opencode.ai) agent definitions, included here as
reference designs — the pattern says a harness "may spawn a native subagent
scoped by a context," and these show what that actually looks like.

A **persona** configures who the agent is for a runtime. A **directed context**
describes what part of the repo it works in. These files are personas: they are
not part of the validated contract, `contextctl` never reads them, and no
context set depends on one existing. A repository with a router and contexts
works with a plain inline read and no personas at all.

## The three roles

| Persona | Mode | Writes | Job |
| ------- | ---- | ------ | --- |
| [context-router](context-router.md) | primary | yes | Select one primary context plus overlays, decide inline-vs-spawn, merge and verify |
| [context-executor](context-executor.md) | subagent | yes | Execute one task slice inside exactly one context, then run its verification contract |
| [context-auditor](context-auditor.md) | subagent | no | Run `contextctl check`, `routes`, and `drift`; report findings and propose route cases |

What each one is optimizing:

| Persona | Optimizes | Mechanism |
| ------- | --------- | --------- |
| context-router | Context budget | Loads one context plus matched overlays, not the whole set. Spawns rather than accumulating unrelated state in one session. |
| context-executor | Blast radius | Write scope is the owned-path list. Work that needs another context's paths returns as a routing decision instead of crossing the boundary. |
| context-auditor | Cost of upkeep | Read-only, so drift detection never competes with a writing agent for the session, and degrades to a manual pass when `contextctl` is absent. |

## What they implement

| Persona | Pattern surface |
| ------- | --------------- |
| context-router | The six-step routing procedure and the execution table; invariant 4 (one primary owner per path) and invariant 5 (overlays reference, never claim) |
| context-executor | Invariant 2 (load or spawn is the runtime's choice) and invariant 1 (coordination, not authorization); the `## Verification` contract |
| context-auditor | The lifecycle table; `references/lifecycle.md` steps 1–2 |

Two behaviors are worth copying into any port:

- **The router refuses to improvise.** No router tables, no `.subagents/`, or a
  matched context whose owned paths are gone: it stops and reports drift rather
  than inventing ownership.
- **The executor refuses to run unscoped.** A spawn with no context file path is
  a pattern violation, not a task to attempt.

## Porting

| Concern | opencode | Claude Code | Harness with no subagents |
| ------- | -------- | ----------- | ------------------------- |
| Location | `~/.config/opencode/agents/`, or `.opencode/agents/` per project | `~/.claude/agents/`, or `.claude/agents/` per project | — |
| Identity | Filename is the agent id | `name` in frontmatter | — |
| Kind | `mode: primary` / `mode: subagent` | Subagent definition; no primary/subagent split | — |
| Tool limits | `permission:` map of `allow` / `ask` / `deny` | `tools:` allow-list, or `disallowedTools: Write, Edit` for the read-only auditor | — |
| Spawning | Router spawns `context-executor` | Router delegates to a subagent | Load each context inline, in sequence |

Without subagents, keep the router's Phase 1 (route), Phase 3 (execute), and
Phase 4 (verify) and drop Phase 2's spawn branch. The routing decision and the
verification contract are the parts that carry the pattern; isolation is an
optimization the runtime either offers or does not.

Contexts are coordination, not authorization. A spawn inherits the caller's
permissions, and the `permission:` block bounds what the persona will attempt,
not what the process is allowed to touch. The auditor's `edit: deny` is a
behavioral guarantee, not a sandbox.

## Configuration notes

**`permission:`, not `tools:`.** The boolean `tools:` map is deprecated in
favor of `permission:` with `allow` / `ask` / `deny`. This is not cosmetic:
opencode loads markdown frontmatter *after* `opencode.json`, and a leftover
`tools:` block is converted into permission rules that silently overwrite the
JSON ones — enough to break pattern-based `permission.task` rules without a
warning. The same ordering means the blocks below override `opencode.json`; if
you centralize permissions there, strip them.

**Declare only what differs from the baseline.** A frontmatter `permission:`
key replaces the corresponding block in `opencode.json` rather than merging
into it. A config with a real deny-list there — `~/.ssh/**`, `*secrets*`,
`rm -rf *`, `sudo *` — loses it for any agent whose frontmatter says
`edit: allow` or `bash: allow`. So the router and the executor declare nothing
but `task:`, and inherit every restriction the JSON already imposes. Override a
key only to tighten it.

**`task: deny` on both subagents.** An executor that can spawn will re-route
rather than return a boundary finding, and an auditor that can spawn will try
to fix what it found. Routing is the router's job; both denials are the pattern
expressed as configuration.

**The auditor's bash patterns.** `"*": deny` first, then the specific allows —
last matching rule wins, so the order is load-bearing. `contextctl` and
`git log` run unattended; nothing else runs at all. Deny rather than ask,
because this block replaces the JSON `bash` rules and a catch-all `ask` would
downgrade every hard deny there to a prompt. The auditor's command set is
known, so denying the rest costs nothing.

Note what this does *not* buy: `bash` is a write vector wherever it is allowed,
so the auditor's read-only property rests on `edit: deny` plus its prompt.
Same rule as the pattern itself — coordination, not authorization.

**`temperature: 0.1`.** Routing is a classification, and the same task should
land on the same context twice running. Low temperature is the cheapest way to
make a routing decision reproducible enough to argue with.

**No `model:` pinned.** The field exists and is worth using — the auditor is
mechanical and runs fine on a small model, while the router carries the
judgment. A pinned model string would date this repo, so the choice is left to
whoever installs these.

**Exactly one `mode: primary`.** Several primary agents leave the operator
guessing which one owns a task. The router is the orchestrator; everything else
is a subagent.

## Install

```bash
ln -s "$PWD/personas/context-router.md"   ~/.config/opencode/agents/context-router.md
ln -s "$PWD/personas/context-executor.md" ~/.config/opencode/agents/context-executor.md
ln -s "$PWD/personas/context-auditor.md"  ~/.config/opencode/agents/context-auditor.md
```

Per project, use `.opencode/agents/` instead. For another harness, port the
frontmatter per the table above; the bodies are harness-neutral prose.

## Provenance

Copied from a working `~/.config/opencode/agents/` set, with two edits so the
reference designs use only vocabulary `PATTERN.md` defines:

- `context-router.md` Phase 1 named a "work-signal table and path table". The
  router has two tables — primary routing and policy overlay — and the paths
  live in the primary table's `Owns` column.
- `context-router.md` Phase 1 said overlays match on "trigger conditions". The
  overlay section that declares them is `## Activation`.

All three also moved from the deprecated `tools:` boolean map to `permission:`,
and gained the `task:` denials described above. The bodies are unchanged.

## Sources

- [opencode: Agents](https://opencode.ai/docs/agents/) — frontmatter fields,
  primary vs. subagent, invocation by auto-delegation, task tool, or `@mention`
- [opencode: Permissions](https://opencode.ai/docs/permissions/) — permission
  keys, `allow` / `ask` / `deny`, glob patterns, last-match-wins
- [Anthropic: Subagents](https://code.claude.com/docs/en/sub-agents) —
  `.claude/agents/` frontmatter for the porting table
- [BSWEN: How to create custom agents in OpenCode CLI](https://docs.bswen.com/blog/2026-03-30-opencode-custom-agents/)
  — least-privilege permissions, one orchestrator, model-to-task sizing
