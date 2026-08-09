---
name: adoption-existing-agents
description: "Rules for adopting a repository that already has instruction files: monolithic AGENTS.md, nested AGENTS.md hierarchies, CLAUDE.md aliases, native personas, and skills."
parent: directed-contexts
metadata:
  author: TGPSKI
  version: "0.1"
---

# Adoption: Repositories with Existing Instructions

Adoption is destructive if done carelessly. The prime directive: **preserve
every rule that is still true; delete nothing without showing the user first.**

## Step 1: Classify every instruction surface

Use the classification table from `PATTERN.md`:

| File                                        | Classification      | Adoption treatment                          |
| ------------------------------------------- | ------------------- | ------------------------------------------- |
| Root `AGENTS.md` with routing table         | Already a router    | Route to audit mode instead                 |
| Root `AGENTS.md`, monolithic                | Split candidate     | Steps 2–4 below                             |
| Nested `AGENTS.md` in subdirectories        | Hierarchical scope  | Step 5 below                                |
| `CLAUDE.md` / `CODEX.md`                    | Harness alias       | Keep as thin pointer to `AGENTS.md`; move unique content into the split |
| `.claude/agents/*`, `.github/agents/*`, `.opencode/agents/*` | Native persona | Preserve untouched; personas are not ownership contexts |
| `.agents/skills/*/SKILL.md`                 | Skill (process)     | Preserve untouched; reference from contexts where relevant |
| `CODEOWNERS`                                | Declared ownership  | Evidence for Phase 2, not an instruction file |

## Step 2: Triage the monolithic `AGENTS.md`

Read the existing file and sort every rule into exactly one bucket:

| Bucket             | Test                                                    | Destination                          |
| ------------------ | ------------------------------------------------------- | ------------------------------------ |
| Universal rule     | Applies regardless of which paths a task touches        | Stays in the root router             |
| Domain knowledge   | Only matters inside one boundary from the Phase 2 table | The owning domain context            |
| Cross-cutting policy | Spans domains; activation-conditioned                 | A policy overlay                     |
| Stale              | References paths/commands that no longer exist          | Show to user; delete on confirmation |
| Duplicate          | Restates something the codebase or CI already enforces  | Show to user; delete on confirmation |

Show the sorted table before moving anything. Rules the user marks
"keep as-is" stay in the router even if they look domain-specific.

## Step 3: Conflicts between surfaces

| Conflict                                            | Resolution                                            |
| --------------------------------------------------- | ----------------------------------------------------- |
| `AGENTS.md` vs. `CLAUDE.md` disagree                | Ask which is authoritative; the other becomes a pointer |
| Instructions vs. codebase disagree                  | The codebase wins; record the stale rule for deletion |
| CODEOWNERS vs. instruction ownership disagree       | Surface in Phase 2 as a contested boundary            |
| Two nested files claim overlapping guidance         | Consolidate into one context; one map per territory   |

## Step 4: Rewrite, don't archaeology

Domain content moved into a context gets rewritten into the template sections
(scope, owned paths, invariants, mistakes, verification) — not pasted
verbatim. Keep the original file available in git history; do not keep a
`AGENTS.md.bak` in the tree.

## Step 5: Nested `AGENTS.md` hierarchies

Decide per nested file:

| Situation                                                        | Action        |
| ---------------------------------------------------------------- | ------------- |
| Harness auto-loads nested files AND content is purely local      | **Retain** — note in the router that the subtree carries its own local file |
| Content duplicates or contradicts a directed context             | **Consolidate** into the context; delete the nested file with user confirmation |
| Nested file is effectively a domain guide already                | **Promote** — move to `.subagents/`, add frontmatter and missing sections |

Never run both systems for the same paths: a path whose guidance lives in a
nested `AGENTS.md` is not also claimed by a directed context.

## Step 6: Personas

Native persona files configure *who the agent is* for one runtime. During
adoption:

- Never delete or rewrite persona files.
- If a persona embeds ownership guidance (paths, invariants), extract that
  into a directed context and have the persona reference it.
- Note in the router which personas exist, so agents don't confuse spawning a
  persona with loading a context.

A repository that wants personas built around the context set rather than
around its own domains can start from the reference designs in `personas/`:
a router, a single-context executor, and a read-only auditor.

## PR shape

Adoption lands as one PR: the new router, the contexts, the index, deletions
the user approved, and pointer-ification of aliases. The diff must show every
removed rule either relocated or explicitly approved for deletion.
