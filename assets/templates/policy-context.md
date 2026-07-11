---
name: {policy-name}
kind: policy
description: {ONE_SENTENCE_CONCERN_DEFINITION}
---

# {OVERLAY_TITLE}

## Scope

{ONE_SENTENCE_CONCERN_DEFINITION_EXPANDED_TO_A_SHORT_PARAGRAPH}

This is a **policy overlay**: it governs a cross-cutting concern across paths
owned by primary contexts. It claims no exclusive paths and grants no
authority.

## Policy surface

<!-- What the overlay governs — semantics, not exclusive paths. -->

- {SURFACE_1: e.g. "every input that crosses a trust boundary"}
- {SURFACE_2}

## Affected contexts

- [{PRIMARY_TITLE}](AGENTS-{PRIMARY}.md) — {which part of it this overlay touches}

## Invariants

- {TRUST_OR_PERFORMANCE_OR_OPERATIONS_RULE_1}
- {RULE_2}

## Activation

Add this overlay to a task when:

| Signal | Example |
| ------ | ------- |
| {ACTIVATION_CONDITION_1} | {EXAMPLE} |
| {ACTIVATION_CONDITION_2} | {EXAMPLE} |

## Review checklist

- [ ] {CONCRETE_REVIEWER_CHECK_1}
- [ ] {CONCRETE_REVIEWER_CHECK_2}

---

Last reviewed: {YYYY-MM-DD}
