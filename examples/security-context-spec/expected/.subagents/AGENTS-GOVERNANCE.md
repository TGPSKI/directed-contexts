---
name: governance
kind: domain
description: Proposals, versioning, release automation, CI, and community surfaces.
---

# Governance and release

## Scope

How the specification evolves and ships: the proposal lifecycle under
`decisions/`, spec version releases, the Makefile that automates both, CI
workflows and repository rulesets, and community documents (README,
contributing, security policy, code of conduct, changelog, license).

## Load or spawn

| Task shape                                  | Mode                                   |
| ------------------------------------------- | -------------------------------------- |
| CI tweak, changelog entry, proposal triage  | Load this file inline                  |
| Release engineering or ruleset changes      | Spawn one subagent scoped by this file |

## Owned paths

- `decisions/**` — proposal template and proposals/accepted/rejected lifecycle
- `.github/**` — CI workflows, rulesets, issue templates, CODEOWNERS
- `Makefile` — build, validation, release, and proposal automation
- `CHANGELOG.md` — release history
- `CONTRIBUTING.md` — contribution process
- `README.md` — project front page
- `SECURITY.md` — vulnerability reporting policy
- `CODE_OF_CONDUCT.md` — community standards
- `LICENSE` — Apache-2.0 license text

## Exclusions

- `spec/**` — owned by [Specification](AGENTS-SPEC.md); this context runs `make release`, it doesn't author spec text
- `tools/**`, `skills/**`, `schema/**`, `examples/**` — owned by their respective contexts; CI *invokes* their gates

## Architecture and invariants

Changes to spec semantics enter as proposals (`make proposal`), get accepted
or rejected (`make accept` / `make reject`), and ship as immutable versions
(`make release`). CI runs the full gate on every PR; release tags are
immutable via rulesets.

Invariants that must stay true:

- No semantic spec change lands without a decision record.
- `make release` is the only path that creates version files or moves the
  latest symlink.
- CI must run lint, format check, tests, builds, and example validation on
  every PR; weakening the gate requires explicit maintainer sign-off.
- Pinned action SHAs in workflows are updated deliberately, never loosened to
  floating tags.

## Common mistakes

| Mistake | Correction |
| ------- | ---------- |
| Hand-editing files under `spec/versions/` during a release | Use `make release VERSION=…`; the target enforces immutability |
| Accepting a proposal by merging its implementation | Move the decision record first (`make accept`), then implement |
| Adding a CI step that executes untrusted repo content | Keep the same read-only posture the scanner promises |

## Verification

- [ ] `make check` passes locally (full CI-equivalent gate)
- [ ] `make proposals` reflects the decision lifecycle after any proposal move
- [ ] Changed workflows keep actions pinned by SHA

## Adjacent contexts

- [Specification](AGENTS-SPEC.md) — versions released here are authored there
- [Schema and examples](AGENTS-SCHEMA.md), [Validator tooling](AGENTS-VALIDATOR.md), [Generator workflow](AGENTS-GENERATOR.md) — their gates are invoked, not owned, by CI

---

Last reviewed: 2026-07-11
