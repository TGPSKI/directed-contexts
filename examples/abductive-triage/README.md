# Golden example: abductive-triage

A context set generated for
[TGPSKI/abductive-triage](https://github.com/TGPSKI/abductive-triage), pinned
in [source.json](source.json). This example proves the pattern is not limited
to language packages: every boundary here is **semantic** — methodology vs.
templates vs. examples — in a repository that is entirely Markdown.

## Why these boundaries

| Context | Boundary rationale |
| ------- | ------------------ |
| Methodology | `SKILL.md`, `THE_METHODOLOGY.md`, and `LANDSCAPE.md` co-change and share one audience (people changing how agents reason). Evidence: domain vocabulary and distinct authoring audience. |
| Templates | `templates/**` has its own contract (progress artifacts, phase routers) and follows the methodology rather than defining it. Evidence: test locality of the vocabulary and dependency direction (templates consume methodology terms). |
| Examples | `examples/**` are frozen instantiations with a different change cadence — they update reactively. Evidence: co-change with template structure, never the reverse. |
| Repository quality | `README.md`/`LICENSE` change for presentation reasons unrelated to reasoning semantics. Deliberately thin — the alternative (folding into methodology) would give one context two audiences. |
| Evidence integrity (overlay) | Labels, the coordinate gate, and artifact structure cut across all three content domains; an overlay keeps their definition single-sourced without claiming paths. |

The router (`AGENTS.md` here in `expected/`) deliberately does **not** own
itself or `.subagents/**` — the context set is maintained by the lifecycle
skill, not by any domain.

## Layout

- `source.json` — pinned source commit metadata
- `inventory.json` — deterministic `contextctl scan` snapshot at that commit
- `expected/` — the complete generated context set, issue template included

The issue template's Context line is `AGENTS.md`, not the source repo's
pre-generation primary surface (`SKILL.md`): the router this run generates
outranks it. See `references/phase-03-generate.md`, Step 7.

## Validate

From the repository root:

```bash
make check-examples
```
