---
name: generator
kind: domain
description: The generate-security-context skill - phases and deterministic scanner.
---

# Generator workflow

## Scope

The agent-facing workflow that produces `.security-context.yaml` files for
target repositories: the `generate-security-context` skill router, its phase
reference files, and the deterministic Go scanner (`scan.go`) that detects
security properties from repository files.

## Load or spawn

| Task shape                                   | Mode                                   |
| -------------------------------------------- | -------------------------------------- |
| Adding a detection signal to the scanner     | Load this file inline                  |
| Restructuring phases or the interview flow   | Spawn one subagent scoped by this file |
| Implementing a new spec field end-to-end     | [Specification](AGENTS-SPEC.md) is primary; this context implements the collection side |

## Owned paths

- `skills/**` — the skill router, phase references, and scanner sources with their tests

## Exclusions

- `tools/**` — owned by [Validator tooling](AGENTS-VALIDATOR.md); the generator produces files, the validator judges them
- `schema/**` — owned by [Schema and examples](AGENTS-SCHEMA.md); generated output must conform, but the contract lives there

## Architecture and invariants

The skill follows Inspect-Decide-Generate: `scan.go` detects everything
derivable from disk, phase files interview only for what scanners can't
infer, and the output is validated before delivery. The scanner splits every
field into detected-value-plus-source so the human can audit provenance.

Invariants that must stay true:

- The scanner is read-only: no writes, no execution of repository-provided
  commands, no reading of secret files, no following symlinks out of the repo.
- Deterministic detection stays in Go; judgment stays in the interview. Never
  move a question into the scanner as a guess, or a detectable fact into the
  interview as a question.
- Same repository state produces identical scan output.
- Generated files always validate against the current schema.

## Common mistakes

| Mistake | Correction |
| ------- | ---------- |
| Asking the user for a value `scan.go` can detect | Add or extend a detector; questions must earn their keep |
| Having the scanner "helpfully" execute a repo's build to learn more | Read files only; execution is out of the threat model |
| Emitting fields the spec doesn't define | Spec first, schema second, generator third |
| Breaking scan determinism with map iteration or timestamps | Sort everything; keep output byte-stable |

## Verification

- [ ] `make test` passes (includes scanner unit tests)
- [ ] `make build-scan` compiles the scanner
- [ ] A generated file for a fixture repo passes `make validate-file FILE=...`
- [ ] Running the scanner twice on the same tree yields identical output

## Adjacent contexts

- [Specification](AGENTS-SPEC.md) — defines what must be collected
- [Schema and examples](AGENTS-SCHEMA.md) — the contract generated output must satisfy
- [Validator tooling](AGENTS-VALIDATOR.md) — the post-generation gate

---

Last reviewed: 2026-07-11
