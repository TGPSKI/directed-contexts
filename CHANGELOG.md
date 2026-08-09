# Changelog

All notable changes to this project will be documented in this file. The
format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

### Added

- `PATTERN.md`: the Directed Contexts pattern specification — vocabulary,
  invariants, context kinds, router contract, ownership matching, route
  cases, and instruction-file classification.
- `SKILL.md`: the `directed-contexts` skill router with operating
  modes for bootstrap, adopt, recover, audit, and decline.
- `references/`: phase modules for coordinate check, boundary model,
  generation, validation, adoption of existing instruction files, and
  lifecycle maintenance.
- `scripts/contextctl.go`: stdlib-only Go tool with `scan` (deterministic
  JSON inventory), `check` (Markdown contract validation), `routes`
  (route-case evaluation), and `drift` (codebase/context-set divergence).
  `scan` reports `instruction_surfaces.primary_surface` — the root file an
  agent reads first, resolved by precedence: Context Router, root `SKILL.md`,
  root `AGENTS.md`, root harness alias.
- `assets/templates/`: skeletons for the root router, context index, domain
  context, policy context, the target-repo lifecycle skill, and the agent
  work-item issue template.
- `.github/ISSUE_TEMPLATE/agent-work-item.md`, and Phase 3 Step 7 generating
  the same template for target repos with the Context line resolved from the
  scan.
- Golden examples for
  [abductive-triage](https://github.com/TGPSKI/abductive-triage) (semantic
  ownership) and
  [security-context-spec](https://github.com/TGPSKI/security-context-spec)
  (mixed spec/tooling/workflow ownership), each with pinned inventories and
  route-case suites.
- Makefile and GitHub Actions CI running vet, format check, unit tests, and
  golden-example validation.
- `LINEAGE.md` documenting [leather](https://github.com/TGPSKI/leather) as
  the prototype implementation and the mechanisms adopted from
  directed-workflows, abductive-triage, and security-context-spec.
- Governance: `OWNERS`, `.github/CODEOWNERS`, and repository rulesets
  (`main` requires the CI check, signed commits, and no force pushes;
  release tags are immutable).
- `personas/`: three reference runtime personas that consume a context set —
  `context-router`, `context-executor`, `context-auditor` — as working
  opencode agent definitions, with a porting table for other harnesses.
  Illustrations, not contract; `contextctl` does not read them.
- `contextctl scan` classifies `.opencode/agents/*.md` as native personas,
  alongside `.claude/agents/` and `.github/agents/`.
