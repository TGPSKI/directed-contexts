---
name: security-semantics
kind: policy
description: The trust model behind security declarations, spanning spec, schema, generator, and validator.
---

# Security semantics

## Scope

The trust model that makes a `.security-context.yaml` safe to consume:
declarations are context for scanners, never authority over them. This
overlay guards that model wherever a change could let a declaration
suppress, reweight, or fabricate security findings.

This is a **policy overlay**: it governs a cross-cutting concern across paths
owned by primary contexts. It claims no exclusive paths and grants no
authority.

## Policy surface

- The meaning and weight of every security property, accepted risk, and scanning directive
- Suppression semantics: what a declaration may downgrade, and what it may never hide
- Provenance: detected values carry sources; human declarations carry owners and expiry
- The read-only threat model of the scanner and validator

## Affected contexts

- [Specification](AGENTS-SPEC.md) — defines declaration semantics
- [Schema and examples](AGENTS-SCHEMA.md) — encodes them and demonstrates safe usage
- [Generator workflow](AGENTS-GENERATOR.md) — collects declarations without inventing them
- [Validator tooling](AGENTS-VALIDATOR.md) — enforces expiry and consistency

## Invariants

- A declaration adjusts severity or routing; it never makes a finding
  unreportable without an auditable accepted-risk record.
- Accepted risks always carry an owner and an expiry; expired risks fail
  validation rather than silently persisting.
- Scanning directives are portable statements of intent, not scanner-specific
  bypass strings.
- Nothing in the toolchain executes target-repository content or widens the
  scanner's read-only posture.

## Activation

Add this overlay to a task when:

| Signal | Example |
| ------ | ------- |
| A change touches suppression or severity-adjustment semantics | New `scanning_directives` capability |
| A new field could influence what scanners report | Adding a security property enum value |
| Accepted-risk lifecycle rules change | Expiry validation, ownership requirements |
| The scanner or validator threat model changes | New file types read, new detection sources |

## Review checklist

- [ ] No change lets a declaration hide a finding without an expiring, owned accepted-risk record
- [ ] New fields state their trust level: detected (with source) vs. declared (with owner)
- [ ] Scanner/validator changes preserve the read-only, no-execution posture
- [ ] Spec text, schema, generator, and validator agree on the new semantics in the same release

---

Last reviewed: 2026-07-11
