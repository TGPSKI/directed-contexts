---
name: phase-04-validate
description: "Run mechanical validation and route-case validation over a generated context set; fix findings before the PR checkpoint."
parent: directed-contexts
metadata:
  author: TGPSKI
  version: "0.1"
---

# Phase 4: Validate

Run deterministic validation over the generated context set, then route
validation. Fix findings and re-run until clean. Route tests perform no
writes.

**Carry forward from prior phases**: generated file list, route-case fixture
path.

## Step 1: Mechanical checks

```bash
go run scripts/contextctl.go check --repo /path/to/target/repo
```

`check` enforces:

- every router link resolves;
- every context appears in the router and in `.subagents/README.md`;
- every primary path has exactly one owner;
- primary ownership sets do not overlap;
- policy overlays do not claim exclusive paths;
- no guide references nonexistent paths;
- all adjacent-context links resolve;
- required sections exist for each context kind;
- verification checklists contain concrete commands or paths;
- review dates are valid `YYYY-MM-DD`;
- guide size remains within limits (`--max-lines`, default 400);
- root router and `.subagents/README.md` agree;
- universal rules are not duplicated in every guide.

| Result                       | Action                                             |
| ---------------------------- | -------------------------------------------------- |
| Clean                        | Continue to route validation                       |
| Structural finding           | Fix the generated file; re-run                     |
| Ownership overlap            | Return to the Phase 2 table — the model is wrong, not the file |
| Path doesn't exist           | Codebase wins: fix the glob or drop the claim      |

`check` does not read `.github/`. Verify the Phase 3 Step 7 template by hand:

```bash
cat .github/ISSUE_TEMPLATE/agent-work-item.md
```

| Status                                              | Action                                              |
| ----------------------------------------------------- | --------------------------------------------------- |
| Context bullet is `AGENTS.md`, and the router exists | Continue                                            |
| Context bullet names a file that does not exist     | Fix it; a template pointing at nothing sends agents nowhere |
| Context bullet is not the router                    | Correct unless this set has no router — then it must be the Phase 1 `primary_surface` |
| File missing and the repo is on GitHub              | Phase 3 skipped Step 7; generate it                 |

## Step 2: Route validation

```bash
go run scripts/contextctl.go routes --repo /path/to/target/repo \
  --cases .subagents/route-cases.json
```

For each case with `paths`, the tool computes owners from the ownership sets
and compares to `expected_primary`; overlays are checked for existence and
kind. Semantic cases (no paths) are validated for context existence only —
their routing quality is a human review item.

| Result                                   | Action                                   |
| ---------------------------------------- | ---------------------------------------- |
| All cases pass                           | Continue                                 |
| Computed owner ≠ expected                | Either the glob or the expectation is wrong — decide which against the codebase |
| Expected context missing                 | Phase 3 skipped a file; generate it      |
| Case matches zero contexts               | Unowned path — assign it or record it as deliberate |

## Step 3: Human review pass

Mechanical checks can't judge content. Verify by reading:

- Each `## Architecture and invariants` section is true of the code today.
- Each `## Verification` command actually runs (spot-check, don't assume).
- Each `## Common mistakes` entry is a real failure mode, not padding.
- The router's execution table matches how this team actually works.
- Semantic route cases route where a knowledgeable teammate would route them.

## Step 4: Wire into CI

Add to the target repo's CI (adapt to its system):

```bash
go run scripts/contextctl.go check  --repo .
go run scripts/contextctl.go routes --repo . --cases .subagents/route-cases.json
```

Deliberately deleting a routing row, duplicating ownership, breaking a link,
or renaming an owned package must cause CI failure. Schedule
`contextctl drift` periodically (see `references/lifecycle.md`).

## Done

The context set is complete when `check` and `routes` are clean, the human
review pass found nothing, and CI runs both. Hand the user the PR checkpoint
from Phase 3.
