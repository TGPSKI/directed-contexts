# directed-contexts — Agent Instructions

This repository defines the Directed Contexts pattern and ships its generator
skill, validation tool, templates, and golden examples.

**Why this repo has no `.subagents/` directory**: by its own rules
(PATTERN.md, invariant 7), a repository with one audience and tightly coupled
surfaces gets one concise `AGENTS.md`, not a manufactured context set. Every
file here serves the single job of generating and validating context sets
elsewhere.

## Rules

- `PATTERN.md` is the specification. If skill text, templates, tool behavior,
  or examples disagree with it, either fix them or change the pattern
  deliberately — never let them drift apart silently.
- The contract is load-bearing in four places at once: `PATTERN.md` (spec),
  `assets/templates/` (what generation produces), `scripts/contextctl.go`
  (what validation accepts), and `examples/*/expected/` (proof they agree).
  A contract change must touch all four in the same PR.
- `contextctl` stays stdlib-only Go, read-only against target repos, and
  byte-stable for `scan`. Never add command execution, network access, or
  nondeterminism.
- Golden examples are pinned to the commits in `examples/*/source.json`.
  Regenerate inventories only via `make regen-inventories`, and only when
  deliberately re-pinning.
- Run `make check` before opening a PR. It runs vet, format check, unit
  tests, and golden-example validation.
- Keep root `SKILL.md` under 500 lines; detail belongs in `references/`.

## Map

| Path | What it is |
| ---- | ---------- |
| `PATTERN.md` | Pattern specification (canonical) |
| `LINEAGE.md` | Ancestry: the leather prototype and mechanism donors |
| `SKILL.md` | Generator skill router |
| `references/` | Phase modules the skill loads |
| `scripts/` | `contextctl` tool and tests |
| `assets/templates/` | Generation skeletons (placeholders in `{braces}`) |
| `personas/` | Reference runtime personas (opencode); illustrations, not contract |
| `examples/` | Golden context sets with pinned inventories |
