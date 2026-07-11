# Contributing

Thanks for your interest in Directed Contexts.

## Ground rules

- **The pattern is the product.** `PATTERN.md` is canonical. Changes to the
  contract (required sections, table formats, frontmatter, glob semantics)
  must update `PATTERN.md`, the templates in `assets/templates/`, the parser
  and checks in `scripts/contextctl.go`, and both golden examples in the same
  PR — they are one contract expressed four ways.
- **`contextctl` stays stdlib-only.** No third-party Go dependencies, no
  network access, no execution of target-repository content, no writes from
  `scan`/`check`/`routes`, byte-stable `scan` output.
- **Golden examples are pinned.** `examples/*/source.json` names the source
  commit each inventory was scanned from. Don't regenerate inventories
  casually; re-pin deliberately with `make regen-inventories` and say why.

## Workflow

1. Fork and branch from `main`.
2. Make your change.
3. Run the full gate:

   ```bash
   make check
   ```

4. Open a PR describing what changed and, for contract changes, which of the
   four contract surfaces you touched.

## Adding a golden example

A new golden example needs:

- `source.json` with the pinned commit of a publicly accessible repository;
- `inventory.json` produced by `contextctl scan` at that commit;
- `expected/` containing a complete, `check`-clean context set;
- `expected/.subagents/route-cases.json` with at least five cases, including
  one cross-domain and one policy-overlay case;
- a `README.md` explaining why each boundary was chosen;
- a new entry in the `EXAMPLES` list in the `Makefile` and in
  `scripts/contextctl_test.go`'s golden test.

## Reporting issues

Use GitHub issues. For validation bugs, include the offending Markdown and
the `contextctl` output. For boundary-modeling discussion, a route case that
routes wrongly is worth a thousand words.
