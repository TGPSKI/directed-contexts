# Lineage

Directed Contexts was not designed on a whiteboard. It was extracted from a
working prototype and hardened with mechanisms proven in three sibling
repositories. This document records where each piece came from, and what the
prototype still teaches the abstraction.

## The prototype: leather

[leather](https://github.com/TGPSKI/leather) — a stdlib-only Go agent runtime
for workstations and home-network servers — is the origin of the pattern. Its
root `AGENTS.md` grew a subagent routing table organically: seventeen
`.subagents/AGENTS-{DOMAIN}.md` guides, an "Owns" column, load-inline versus
spawn-scoped semantics, and a dedicated lifecycle skill
(`agents-doc-lifecycle`) that keeps the guides synchronized with the
codebase. Everything in `PATTERN.md` that feels field-tested is: the
router-plus-guides shape, the one-primary-owner rule, cross-cutting overlays
(leather's security, performance, operations, and integrations guides), and
the observation that the same file serves both a native subagent harness and
a plain inline read.

Two lessons from leather constrain this repository's guidance:

1. **Context count scales with review surfaces.** Leather runs roughly a
   dozen primary contexts plus overlays, and is healthy at that size because
   each guide carries distinct mistakes and verification. The boundary-model
   guidance in `references/phase-02-boundary-model.md` therefore scales with
   independent review surfaces rather than imposing an absolute cap.
2. **A third ownership kind exists in the wild.** Leather's replay guide
   declares itself "the canonical replay spec" and owns a *feature slice*
   across paths held by four other contexts; its agent-definition guide owns
   a file format rather than a path. These are neither disjoint path owners
   (`kind: domain`) nor cross-cutting policies (`kind: policy`). The v0.1
   contract deliberately does not model them — slice contexts are the
   leading candidate for a third kind in a future version, once the golden
   examples can demonstrate one without weakening the disjointness invariant
   that makes `contextctl check` decisive.

Leather predates this contract, so its live context set does not validate
under `contextctl check` (no frontmatter, no owned-paths sections, no review
footers). That is the adoption gap the generator's *adopt* mode exists to
close, not a defect in the prototype.

## Mechanism donors

| Repository | What it contributed |
| ---------- | ------------------- |
| [directed-workflows](https://github.com/TGPSKI/directed-workflows) | The generator-skill shape: Inspect→Decide→Generate, status-action tables instead of prose branching, ask-less-infer-more, thin routers over independently invocable reference modules, carry-forward data, and PR checkpoints. |
| [abductive-triage](https://github.com/TGPSKI/abductive-triage) | The pre-generation gate: verify the coordinate system before modeling anything (`references/phase-01-coordinate-check.md`), and the competing-hypothesis table for ambiguous boundaries in phase 2. |
| [security-context-spec](https://github.com/TGPSKI/security-context-spec) | The deterministic/human split: a stdlib-only Go scanner detects every fact that lives on disk, humans decide only what cannot be inferred, and executable validation plus drift detection guard the result. `contextctl` is modeled directly on its scanner and validator. |

## The naming

*Directed Contexts* sits beside *Directed Workflows* deliberately: a directed
workflow encodes a **process** an agent walks a user through; a directed
context encodes a **territory** an agent operates inside. Both are portable
Markdown owned by the repository, both are routed by a thin canonical file,
and both are validated by deterministic tooling rather than good intentions.
