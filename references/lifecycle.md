---
name: lifecycle
description: "Audit and maintenance loop for an existing context set: drift detection, split/merge decisions, review-date hygiene."
parent: directed-contexts
metadata:
  author: TGPSKI
  version: "0.1"
---

# Lifecycle: Audit and Drift

For repositories where the router and contexts already exist. The goal is to
keep the map matching the territory with minimal ceremony.

## Step 1: Mechanical audit

```bash
go run scripts/contextctl.go check --repo /path/to/target/repo
go run scripts/contextctl.go drift --repo /path/to/target/repo
```

`drift` reports:

- new unowned packages;
- deleted or renamed owned paths;
- newly overlapping patterns;
- stale review dates (`--max-age-days`, default 180);
- missing build/test commands referenced by verification checklists;
- new entry points or trust surfaces;
- contexts above the split threshold (`--max-lines`, default 400);
- contexts below the merge threshold (`--min-lines`, default 25).

## Step 2: Triage findings

| Finding                          | Action                                                        |
| -------------------------------- | ------------------------------------------------------------- |
| New unowned package              | Assign to an existing context, or open a Phase 2 mini-review if it's a new domain |
| Owned path deleted/renamed       | Update the owning context's globs; codebase wins              |
| Overlapping ownership            | Return to the boundary table; one primary owner per path      |
| Stale review date                | Re-read the guide against the code; fix or confirm, then re-date |
| Verification command missing     | Replace with a command that exists; never leave aspirational commands |
| New entry point / trust surface  | Check whether an overlay's activation table covers it         |
| Issue-template Context line points at a moved or deleted file | Repoint it at the current primary instruction surface |
| Context above split threshold    | Step 3                                                        |
| Context below merge threshold    | Step 4                                                        |

## Step 3: Splitting a context

Split only along a behavioral boundary — re-run the Phase 2 evidence list on
the oversized context's paths. A valid split produces two contexts that each
satisfy: disjoint owned paths, a one-sentence boundary definition, their own
verification commands, and different common-mistake tables. If the mistake
tables would be identical, the split is cosmetic; tighten the guide instead.

## Step 4: Merging contexts

Merge when two contexts always co-change, share a verification checklist, or
one has decayed to a stub. The merged context keeps the union of owned paths
and the stricter invariants. Update the router, the index, adjacent-context
links in neighbors, and any route cases naming the retired context.

## Step 5: Route-case upkeep

Route cases rot silently. On every audit:

- Re-run `contextctl routes`; fix failures per Phase 4 rules.
- Add a route case for any incident where an agent routed wrongly since the
  last audit — the suite grows from real misroutes.
- Retire cases naming contexts that no longer exist.

## Step 6: Re-date and land

Every guide touched in the audit gets today's `Last reviewed:` date. Guides
read but unchanged also get re-dated — the date asserts review, not
modification. Land the audit as one PR with `check`, `routes`, and `drift`
clean.

## Cadence

| Trigger                             | Scope                                    |
| ----------------------------------- | ---------------------------------------- |
| CI on every PR                      | `check` + `routes` (cheap, blocking)     |
| Scheduled (monthly) or pre-release  | `drift` + Steps 2–6                      |
| A new top-level package lands       | Immediate ownership assignment           |
| An agent visibly misroutes          | Add a route case; re-check the router tables |
